package shrinkee

import (
	"context"
	"errors"
)

const defaultConcurrency = 4

// FileResult is what happened to one file of ProcessMany.
type FileResult struct {
	// ID is your own ID, else the path, else the position in the input.
	ID string
	// OK is true when there is a Result.
	OK bool
	// Result is the new image.
	Result *ImageResult
	// Err says why there is no image.
	Err *APIError
}

// Files yields the input one file at a time. It stops when yield returns false.
type Files func(yield func(File) bool)

// Slice makes Files of a list you already have.
func Slice(files ...File) Files {
	return func(yield func(File) bool) {
		for _, file := range files {
			if !yield(file) {
				return
			}
		}
	}
}

// ManyOptions are the options of ProcessMany, the same for every file.
type ManyOptions struct {
	// Operation is optimize (default) or resize.
	Operation string
	// Concurrency is the number of images sent at the same time, 1 to 16. The default is 4.
	Concurrency int
	// Format is webp, avif, jpeg, png or jxl.
	Format string
	// Quality is 1 to 100. The default is 75.
	Quality *int
	// MaxWidth is the largest width in pixels, for optimize.
	MaxWidth *int
	// MaxHeight is the largest height in pixels, for optimize.
	MaxHeight *int
	// Width is the target width in pixels, for resize.
	Width *int
	// Height is the target height in pixels, for resize.
	Height *int
	// ResizeMode is the mode of resize.
	ResizeMode string
	// OnResult is called with each result before it is sent on the channel, one call at a time.
	OnResult func(FileResult)
}

// job checks the options. An option of the other operation is refused: the images would be billed without it.
func (o ManyOptions) job() (job, error) {
	switch o.Operation {
	case "", "optimize":
		if o.Width != nil || o.Height != nil || o.ResizeMode != "" {
			return job{}, invalid("Width, Height and ResizeMode belong to the operation resize")
		}
		return processJob("/v1/optimize", ProcessOptions{
			Format: o.Format, Quality: o.Quality, MaxWidth: o.MaxWidth, MaxHeight: o.MaxHeight,
		})
	case "resize":
		if o.MaxWidth != nil || o.MaxHeight != nil {
			return job{}, invalid("MaxWidth and MaxHeight belong to the operation optimize")
		}
		return resizeJob(ResizeOptions{
			Width: o.Width, Height: o.Height, ResizeMode: o.ResizeMode, Format: o.Format, Quality: o.Quality,
		})
	}
	return job{}, invalid("operation must be optimize or resize")
}

// ProcessMany optimizes or resizes many images, one request each. Results arrive in the order the images finish.
//
// Read the channel to the end, or cancel the context. The input is read only as slots free up, and a file over
// 50 MiB fails without a request. After a 401, 402, 403 or DAILY_CAP_REACHED no new files are started: the rest get
// ABORTED_AFTER_FATAL. The error is for refused options; a file that fails is a FileResult of its own.
func (c *Client) ProcessMany(ctx context.Context, files Files, options ManyOptions) (<-chan FileResult, error) {
	job, err := options.job()
	if err != nil {
		return nil, err
	}
	if options.Concurrency == 0 {
		options.Concurrency = defaultConcurrency
	}
	if options.Concurrency < 1 || options.Concurrency > maxConcurrency {
		return nil, invalid("concurrency must be an integer from 1 to 16")
	}
	run := &run{client: c, ctx: ctx, job: job, out: make(chan FileResult), onResult: options.OnResult}
	go run.all(stream(ctx, files), options.Concurrency)
	return run.out, nil
}

// run is one call of ProcessMany.
type run struct {
	client   *Client
	ctx      context.Context
	job      job
	out      chan FileResult
	onResult func(FileResult)
}

func (r *run) all(input <-chan File, concurrency int) {
	defer close(r.out)
	finished := make(chan FileResult, concurrency)
	running, position := 0, 0
	more := true
	var fatal *APIError
	for running > 0 || (more && fatal == nil) {
		var incoming <-chan File
		if running < concurrency && fatal == nil && more {
			incoming = input
		}
		select {
		case <-r.ctx.Done():
			// The requests that run end with the context. The input is not waited for: it may never yield.
			for ; running > 0; running-- {
				<-finished
			}
			return
		case file, ok := <-incoming:
			if !ok {
				more = false
				continue
			}
			go func(position int) { finished <- r.one(file, position) }(position)
			running++
			position++
		case result := <-finished:
			running--
			if fatal == nil && result.Err != nil && result.Err.isFatal() {
				fatal = result.Err
			}
			r.deliver(result)
		}
	}
	if fatal != nil {
		r.abortRest(input, position, fatal)
	}
}

// abortRest reports every file that was not sent because of a fatal error.
func (r *run) abortRest(input <-chan File, position int, fatal *APIError) {
	for {
		select {
		case <-r.ctx.Done():
			return
		case file, ok := <-input:
			if !ok {
				return
			}
			r.deliver(FileResult{ID: file.resultID(position), Err: abortedAfter(fatal)})
			position++
		}
	}
}

// deliver hands a result to the caller. After a cancel nothing more is reported.
func (r *run) deliver(result FileResult) {
	if r.ctx.Err() != nil {
		return
	}
	if r.onResult != nil {
		r.onResult(result)
	}
	select {
	case <-r.ctx.Done():
	case r.out <- result:
	}
}

func (r *run) one(file File, position int) FileResult {
	result := FileResult{ID: file.resultID(position)}
	image, err := r.client.send(r.ctx, r.job, file, "", r.client.retriesOfMany, MaxFileBytes)
	if err == nil {
		result.OK, result.Result = true, image
		return result
	}
	if !errors.As(err, &result.Err) {
		// What remains is a file that cannot be read, or a cancel, which deliver drops.
		result.Err = invalid(err.Error())
		result.Err.cause = err
	}
	return result
}

// stream turns the input into a channel that ends with the input or with the context.
func stream(ctx context.Context, files Files) <-chan File {
	input := make(chan File)
	go func() {
		defer close(input)
		files(func(file File) bool {
			select {
			case <-ctx.Done():
				return false
			case input <- file:
				return true
			}
		})
	}()
	return input
}
