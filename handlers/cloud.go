package handlers

import (
	"context"
	"errors"
	"io"
	"sort"

	"github.com/cloudinary/cloudinary-go/v2/api"
	"github.com/cloudinary/cloudinary-go/v2/api/admin"
	"github.com/cloudinary/cloudinary-go/v2/api/uploader"
)

// Cloudinary storage. Files are stored with public_id = name (no extension);
// the returned URL is the full https URL, which both frontends use as-is.

func (s *Studio) cloudUpload(ctx context.Context, r io.Reader, publicID string) (fileInfo, error) {
	res, err := s.Cloud.Upload.Upload(ctx, r, uploader.UploadParams{
		PublicID:     publicID,
		ResourceType: "auto",
		Overwrite:    api.Bool(false),
	})
	if err != nil {
		return fileInfo{}, err
	}
	if res.Error.Message != "" || res.SecureURL == "" {
		return fileInfo{}, errors.New("cloudinary: " + res.Error.Message)
	}
	return fileInfo{Name: res.PublicID, URL: res.SecureURL, Size: int64(res.Bytes), Modified: res.CreatedAt}, nil
}

func (s *Studio) cloudList(ctx context.Context) ([]fileInfo, error) {
	files := []fileInfo{}
	cursor := ""
	for {
		res, err := s.Cloud.Admin.Assets(ctx, admin.AssetsParams{AssetType: api.Image, MaxResults: 500, NextCursor: cursor})
		if err != nil {
			return nil, err
		}
		if res.Error.Message != "" {
			return nil, errors.New("cloudinary: " + res.Error.Message)
		}
		for _, a := range res.Assets {
			files = append(files, fileInfo{Name: a.PublicID, URL: a.SecureURL, Size: int64(a.Bytes), Modified: a.CreatedAt})
		}
		if res.NextCursor == "" {
			break
		}
		cursor = res.NextCursor
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Modified.After(files[j].Modified) })
	return files, nil
}

func (s *Studio) cloudDelete(ctx context.Context, publicID string) error {
	res, err := s.Cloud.Upload.Destroy(ctx, uploader.DestroyParams{PublicID: publicID, ResourceType: "image", Invalidate: api.Bool(true)})
	if err != nil {
		return err
	}
	if res.Error.Message != "" {
		return errors.New("cloudinary: " + res.Error.Message)
	}
	return nil
}
