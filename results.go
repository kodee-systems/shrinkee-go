package shrinkee

import "fmt"

// ImageResult is the image from one successful call.
type ImageResult struct {
	// Data is the image.
	Data []byte
	// ContentType is the media type of the image, for example image/webp.
	ContentType string
	// RequestID is the ID of the request. Include it when you contact support.
	RequestID string
	// OriginalKept is true when the original came back and was not billed.
	OriginalKept bool
}

// String gives the size of the image, not its bytes: printing a result must not print the picture.
func (r ImageResult) String() string {
	return fmt.Sprintf("ImageResult{Data: %d bytes, ContentType: %q, RequestID: %q, OriginalKept: %t}",
		len(r.Data), r.ContentType, r.RequestID, r.OriginalKept)
}

// GoString is String for the %#v verb.
func (r ImageResult) GoString() string {
	return "shrinkee." + r.String()
}

// Whoami says who an API key belongs to.
type Whoami struct {
	// UserID is the user who owns the key.
	UserID string `json:"userId"`
	// APIKeyID is the key itself, by its ID.
	APIKeyID string `json:"apiKeyId"`
	// AccountID is the account that pays.
	AccountID string `json:"accountId"`
	// Organization is the name of the organization.
	Organization string `json:"organization"`
	// WorkspaceID is the workspace of the key.
	WorkspaceID string `json:"workspaceId"`
	// WorkspaceName is the name of the workspace, or its ID when it has no name.
	WorkspaceName string `json:"workspaceName"`
}
