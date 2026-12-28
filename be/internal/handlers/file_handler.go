package handlers

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/reshap0318/hadirYuk/internal/dtos"
	"github.com/reshap0318/hadirYuk/internal/helpers"
)

// FileUpload handles file upload.
// @Summary Upload file
// @Description Upload a file to temporary storage
// @Tags file
// @Accept multipart/form-data
// @Produce json
// @Security BearerAuth
// @Param file formData file true "File to upload"
// @Success 200 {object} dtos.UploadFileResponse
// @Failure 400 {object} map[string]string
// @Failure 500 {object} map[string]string
// @Router /api/auth/upload [post]
func (h *Handlers) FileUpload(c *gin.Context) {
	_, header, err := c.Request.FormFile("file")
	if err != nil {
		helpers.BadRequest(c, "File is required")
		return
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if ext == "" {
		helpers.BadRequest(c, "File extension is required")
		return
	}

	fileUUID := uuid.New().String()
	uploadDir := "storage/public/tmp"

	// Pass only the UUID as CustomName — SaveUploadedFileWithOpts appends the original extension.
	filePath, err := helpers.SaveUploadedFileWithOpts(c, "file", uploadDir, &helpers.SaveFileOptions{
		CustomName: fileUUID,
	})
	if err != nil {
		helpers.HandleError(c, err, fmt.Sprintf("Failed to upload file: %v", err))
		return
	}

	helpers.OK(c, "File uploaded successfully", dtos.UploadFileResponse{
		UUID: fileUUID,
		URL:  helpers.GetFileURL(filePath),
	})
}

// StorageFile serves an uploaded file to whoever has a link made by helpers.GetFileURL: <img> cannot send a token.
// "private" keeps Cloudflare from serving a cached copy after the link has expired.
func StorageFile(c *gin.Context) {
	c.Header("Cache-Control", "private")
	c.Header("Content-Security-Policy", "sandbox; default-src 'none'")
	c.Header("X-Content-Type-Options", "nosniff")

	name := strings.TrimPrefix(path.Clean(c.Request.URL.Path), "/")
	validUntil, ok := helpers.CheckFileURL(name, c.Query("expires"), c.Query("signature"))
	if !ok || !strings.HasPrefix(name, "storage/public/") {
		helpers.Forbidden(c, "Tautan file tidak valid atau sudah kedaluwarsa")
		return
	}

	if info, err := os.Stat(name); err != nil || info.IsDir() {
		helpers.NotFound(c, "File tidak ditemukan")
		return
	}

	c.Header("Cache-Control", fmt.Sprintf("private, max-age=%d", int(time.Until(validUntil).Seconds())))
	c.Header("Content-Type", helpers.FileContentType(name))
	c.File(name)
}
