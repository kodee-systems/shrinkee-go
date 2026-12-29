package shrinkee

// Int returns a pointer to n, for optional numbers such as Quality.
func Int(n int) *int {
	return &n
}

// ProcessOptions says what Process and Optimize do. The zero value keeps the format of the image.
type ProcessOptions struct {
	// Format is webp, avif, jpeg, png or jxl.
	Format string
	// Quality is 1 to 100. The default is 75.
	Quality *int
	// MaxWidth is the largest width in pixels.
	MaxWidth *int
	// MaxHeight is the largest height in pixels.
	MaxHeight *int
	// IdempotencyKey is your own key for this job, 8 to 128 characters. The default is a new key for each call.
	IdempotencyKey string
}

// ResizeOptions says what Resize does. Set Width, Height or both.
type ResizeOptions struct {
	// Width is the target width in pixels.
	Width *int
	// Height is the target height in pixels.
	Height *int
	// ResizeMode is fit (default), cover, contain, inside or outside.
	ResizeMode string
	// Format is webp, avif, jpeg, png or jxl.
	Format string
	// Quality is 1 to 100. The default is 75.
	Quality *int
	// IdempotencyKey is your own key for this job, 8 to 128 characters. The default is a new key for each call.
	IdempotencyKey string
}
