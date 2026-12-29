package shrinkee

import (
	"slices"
	"strconv"
)

var (
	formats     = []string{"webp", "avif", "jpeg", "png", "jxl"}
	resizeModes = []string{"fit", "cover", "contain", "inside", "outside"}
)

// job is the endpoint and the form fields of one image call, checked before anything is sent.
type job struct {
	path   string
	fields map[string]string
}

func processJob(path string, options ProcessOptions) (job, error) {
	err := firstError(
		checkFormat(options.Format),
		checkQuality(options.Quality),
		checkPositive("max_width", options.MaxWidth),
		checkPositive("max_height", options.MaxHeight),
	)
	made := job{path: path, fields: map[string]string{}}
	made.set("format", options.Format)
	made.setNumber("quality", options.Quality)
	made.setNumber("max_width", options.MaxWidth)
	made.setNumber("max_height", options.MaxHeight)
	return made, err
}

func resizeJob(options ResizeOptions) (job, error) {
	if options.Width == nil && options.Height == nil {
		return job{}, invalid("resize requires width or height")
	}
	err := firstError(
		checkPositive("width", options.Width),
		checkPositive("height", options.Height),
		checkResizeMode(options.ResizeMode),
		checkFormat(options.Format),
		checkQuality(options.Quality),
	)
	made := job{path: "/v1/resize", fields: map[string]string{}}
	made.setNumber("width", options.Width)
	made.setNumber("height", options.Height)
	made.set("resize_mode", options.ResizeMode)
	made.set("format", options.Format)
	made.setNumber("quality", options.Quality)
	return made, err
}

func (j job) set(name, value string) {
	if value != "" {
		j.fields[name] = value
	}
}

func (j job) setNumber(name string, value *int) {
	if value != nil {
		j.fields[name] = strconv.Itoa(*value)
	}
}

func firstError(errs ...error) error {
	for _, err := range errs {
		if err != nil {
			return err
		}
	}
	return nil
}

func checkFormat(format string) error {
	if format != "" && !slices.Contains(formats, format) {
		return invalid("format must be webp, avif, jpeg, png or jxl")
	}
	return nil
}

func checkResizeMode(mode string) error {
	if mode != "" && !slices.Contains(resizeModes, mode) {
		return invalid("resize_mode must be fit, cover, contain, inside or outside")
	}
	return nil
}

func checkQuality(quality *int) error {
	if quality != nil && (*quality < 1 || *quality > 100) {
		return invalid("quality must be an integer from 1 to 100")
	}
	return nil
}

func checkPositive(name string, value *int) error {
	if value != nil && *value < 1 {
		return invalid(name + " must be a positive integer")
	}
	return nil
}
