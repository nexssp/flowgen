package library

import "os"

type InspectFileRequest struct {
	Path string `json:"path"`
}

type InspectFileResponse struct {
	Name        string `json:"name"`
	Size        int64  `json:"size"`
	IsDirectory bool   `json:"is_directory"`
}

// InspectFile demonstrates a metadata-only filesystem query with os.Stat.
func InspectFile(request InspectFileRequest) (InspectFileResponse, error) {
	info, err := os.Stat(request.Path)
	if err != nil {
		return InspectFileResponse{}, err
	}
	return InspectFileResponse{Name: info.Name(), Size: info.Size(), IsDirectory: info.IsDir()}, nil
}
