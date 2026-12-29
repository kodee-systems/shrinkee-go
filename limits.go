package shrinkee

// The limits of the API.
const (
	// MaxFileBytes is the largest file the API takes: 50 MiB.
	MaxFileBytes int64 = 50 * 1024 * 1024
	// MaxPixels is the largest picture in pixels, width times height: 33,554,432.
	MaxPixels int64 = 2048 * 65536 / 4
	// MaxDimension is the longest side in pixels.
	MaxDimension = 16_384
	// DefaultQuality is the quality the API uses when none is given.
	DefaultQuality = 75
)
