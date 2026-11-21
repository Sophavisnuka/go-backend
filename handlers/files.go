package handlers

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
)

const maxUpload = 20 << 20 // 20 MB

var (
	allowedTypes = map[string]string{
		"image/jpeg":      ".jpg",
		"image/png":       ".png",
		"image/gif":       ".gif",
		"image/webp":      ".webp",
		"application/pdf": ".pdf",
	}
	unsafeChars = regexp.MustCompile(`[^A-Za-z0-9._-]+`)
)

type fileInfo struct {
	Name     string    `json:"name"`
	URL      string    `json:"url"`
	Size     int64     `json:"size"`
	Modified time.Time `json:"modified"`
}

func fileURL(name string) string { return "/uploads/" + name }

// UploadFile stores an image/PDF in the local uploads folder and returns its URL.
func (s *Studio) UploadFile(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxUpload+1<<20)
	fh, err := c.FormFile("file")
	if err != nil {
		fail(c, http.StatusBadRequest, errors.New("send a multipart form field named 'file' (max 20MB)"))
		return
	}
	src, err := fh.Open()
	if err != nil {
		fail(c, http.StatusBadRequest, err)
		return
	}
	defer src.Close()

	// Decide the type from the content, not the client-supplied name/header.
	head := make([]byte, 512)
	n, _ := io.ReadFull(src, head)
	ext, ok := allowedTypes[http.DetectContentType(head[:n])]
	if !ok {
		fail(c, http.StatusUnsupportedMediaType, errors.New("only jpg, png, gif, webp and pdf files are allowed"))
		return
	}
	if _, err := src.Seek(0, io.SeekStart); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}

	base := strings.TrimSuffix(filepath.Base(fh.Filename), filepath.Ext(fh.Filename))
	base = strings.Trim(unsafeChars.ReplaceAllString(base, "-"), "-.")
	if base == "" {
		base = "file"
	}
	name := fmt.Sprintf("%d-%s%s", time.Now().UnixMilli(), base, ext)

	if s.Cloud != nil {
		info, err := s.cloudUpload(c.Request.Context(), src, strings.TrimSuffix(name, ext))
		if err != nil {
			fail(c, http.StatusBadGateway, err)
			return
		}
		c.JSON(http.StatusCreated, info)
		return
	}

	dst, err := os.OpenFile(filepath.Join(s.UploadDir, name), os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	defer dst.Close()
	if _, err := io.Copy(dst, src); err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	c.JSON(http.StatusCreated, fileInfo{Name: name, URL: fileURL(name), Size: fh.Size, Modified: time.Now()})
}

func (s *Studio) ListFiles(c *gin.Context) {
	if s.Cloud != nil {
		files, err := s.cloudList(c.Request.Context())
		if err != nil {
			fail(c, http.StatusBadGateway, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"files": files})
		return
	}
	entries, err := os.ReadDir(s.UploadDir)
	if err != nil {
		fail(c, http.StatusInternalServerError, err)
		return
	}
	files := []fileInfo{}
	for _, e := range entries {
		if e.IsDir() || strings.HasPrefix(e.Name(), ".") {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue
		}
		files = append(files, fileInfo{e.Name(), fileURL(e.Name()), info.Size(), info.ModTime()})
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Modified.After(files[j].Modified) })
	c.JSON(http.StatusOK, gin.H{"files": files})
}

func (s *Studio) DeleteFile(c *gin.Context) {
	name := c.Param("name")
	// filepath.Base blocks path traversal like ../../x
	if name != filepath.Base(name) || strings.HasPrefix(name, ".") {
		fail(c, http.StatusBadRequest, errors.New("invalid file name"))
		return
	}
	if s.Cloud != nil {
		if err := s.cloudDelete(c.Request.Context(), name); err != nil {
			fail(c, http.StatusBadGateway, err)
			return
		}
		c.Status(http.StatusNoContent)
		return
	}
	if err := os.Remove(filepath.Join(s.UploadDir, name)); err != nil {
		if os.IsNotExist(err) {
			fail(c, http.StatusNotFound, errors.New("file not found"))
			return
		}
		fail(c, http.StatusInternalServerError, err)
		return
	}
	c.Status(http.StatusNoContent)
}
