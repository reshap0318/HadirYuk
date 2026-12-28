package helpers

import (
	"crypto/hmac"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

var defaultAllowedExts = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".gif":  true,
	".webp": true,
	".jfif": true,
}

const defaultMaxSizeMB = 5

type SaveFileOptions struct {
	AllowedExts []string
	MaxSizeMB   int
	CustomName  string
}

func SaveUploadedFileWithOpts(c *gin.Context, fieldName string, uploadDir string, opts *SaveFileOptions) (string, error) {
	file, header, err := c.Request.FormFile(fieldName)
	if err != nil {
		return "", err
	}
	defer file.Close()

	allowedExts := defaultAllowedExts
	maxSize := int64(defaultMaxSizeMB) * 1024 * 1024

	if opts != nil {
		if len(opts.AllowedExts) > 0 {
			allowedExts = make(map[string]bool)
			for _, ext := range opts.AllowedExts {
				allowedExts[strings.ToLower(ext)] = true
			}
		}
		if opts.MaxSizeMB > 0 {
			maxSize = int64(opts.MaxSizeMB) * 1024 * 1024
		}
	}

	if header.Size > maxSize {
		return "", fmt.Errorf("file size exceeds maximum allowed size of %dMB", maxSize/1024/1024)
	}

	ext := strings.ToLower(filepath.Ext(header.Filename))
	if !allowedExts[ext] {
		return "", fmt.Errorf("file type %s is not allowed", ext)
	}

	if err := os.MkdirAll(uploadDir, os.ModePerm); err != nil {
		return "", fmt.Errorf("failed to create upload directory: %w", err)
	}

	var fileName string
	if opts != nil && opts.CustomName != "" {
		fileName = opts.CustomName + ext
	} else {
		randomStr, err := GenerateRandomString(4)
		if err != nil {
			return "", fmt.Errorf("failed to generate random string: %w", err)
		}
		fileName = fmt.Sprintf("%d_%s%s", time.Now().UnixNano(), randomStr, ext)
	}

	filePath := filepath.Join(uploadDir, fileName)

	dst, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to create file: %w", err)
	}
	defer dst.Close()

	if _, err = io.Copy(dst, file); err != nil {
		return "", fmt.Errorf("failed to save file: %w", err)
	}

	normalizedDir := strings.ReplaceAll(filepath.ToSlash(uploadDir), "\\", "/")
	return fmt.Sprintf("%s/%s", normalizedDir, fileName), nil
}

func SaveUploadedFile(c *gin.Context, fieldName string, uploadDir string) (string, error) {
	return SaveUploadedFileWithOpts(c, fieldName, uploadDir, nil)
}

func DeleteFile(filePath string) error {
	if filePath == "" {
		return nil
	}
	if _, err := os.Stat(filePath); os.IsNotExist(err) {
		return nil
	}
	return os.Remove(filePath)
}

// A file link works for 8 to 12 hours: a page opened in the morning lasts the working day, and because the expiry
// moves only every 4 hours, the browser can cache the photo in between.
const (
	fileURLStep     = 4 * time.Hour
	fileURLLifetime = 12 * time.Hour
)

// GetFileURL returns a signed link to a stored file. Never store it: keep the path and sign again on every response.
func GetFileURL(path string) string {
	if path == "" {
		return ""
	}
	baseURL := GetEnv("APP_URL", "http://localhost:8080")
	normalizedPath := strings.ReplaceAll(path, "\\", "/")
	expires := nowFunc().Truncate(fileURLStep).Add(fileURLLifetime).Unix()
	return fmt.Sprintf("%s/%s?expires=%d&signature=%s",
		strings.TrimRight(baseURL, "/"), normalizedPath, expires, signFilePath(normalizedPath, expires))
}

// signFilePath returns "" without QR_SECRET_KEY. The key is derived so that a QR code signature is never a file signature.
func signFilePath(path string, expires int64) string {
	secret := GetEnv("QR_SECRET_KEY", "")
	if secret == "" {
		return ""
	}
	key := hmacSHA256([]byte(secret), "hadiryuk/file-url/v1")
	return hex.EncodeToString(hmacSHA256(key, fmt.Sprintf("%s\n%d", path, expires)))
}

// CheckFileURL reports whether the signature belongs to the path and is not expired, and until when it is valid.
func CheckFileURL(path, expires, signature string) (time.Time, bool) {
	unix, err := strconv.ParseInt(expires, 10, 64)
	if err != nil {
		return time.Time{}, false
	}
	want := signFilePath(path, unix)
	validUntil := time.Unix(unix, 0)
	ok := want != "" && hmac.Equal([]byte(want), []byte(signature)) && nowFunc().Before(validUntil)
	return validUntil, ok
}

// findByUUID returns the path of the file in dir whose name is the given upload UUID.
// The ID comes from the user and ends up in a glob pattern, so only the plain 36-character
// form is accepted: "../", "*" and the like would reach other people's files.
func findByUUID(fileUUID, dir string) (string, error) {
	if len(fileUUID) != 36 || uuid.Validate(fileUUID) != nil {
		return "", &CustomError{Message: "ID file tidak valid, unggah ulang filenya"}
	}

	files, err := filepath.Glob(filepath.Join(dir, fileUUID+".*"))
	if err != nil {
		return "", fmt.Errorf("failed to search file: %w", err)
	}
	if len(files) == 0 {
		return "", fmt.Errorf("file not found for uuid: %s", fileUUID)
	}
	return files[0], nil
}

func CopyFile(fileUUID, srcDir, destDir string) (string, error) {
	srcPath, err := findByUUID(fileUUID, srcDir)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(srcPath)
	destPath := filepath.Join(destDir, fileUUID+ext)

	if err := copyFileInternal(srcPath, destPath); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	normalizedPath := strings.ReplaceAll(filepath.ToSlash(destPath), "\\", "/")
	return normalizedPath, nil
}

func copyFileInternal(src, dst string) error {
	sourceFile, err := os.Open(src)
	if err != nil {
		return fmt.Errorf("failed to open source file: %w", err)
	}
	defer sourceFile.Close()

	if err := os.MkdirAll(filepath.Dir(dst), os.ModePerm); err != nil {
		return fmt.Errorf("failed to create destination directory: %w", err)
	}

	destFile, err := os.Create(dst)
	if err != nil {
		return fmt.Errorf("failed to create destination file: %w", err)
	}
	defer destFile.Close()

	if _, err = io.Copy(destFile, sourceFile); err != nil {
		return fmt.Errorf("failed to copy file: %w", err)
	}

	return nil
}

type FileMetadata struct {
	UUID      string
	Extension string
	SizeBytes int64
	SizeMB    float64
	FullPath  string
}

func GetFileMetadata(fileUUID, dir string) (*FileMetadata, error) {
	srcPath, err := findByUUID(fileUUID, dir)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(srcPath)
	if err != nil {
		return nil, fmt.Errorf("failed to stat file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(srcPath))
	sizeMB := float64(info.Size()) / 1024.0 / 1024.0

	return &FileMetadata{
		UUID:      fileUUID,
		Extension: ext,
		SizeBytes: info.Size(),
		SizeMB:    sizeMB,
		FullPath:  srcPath,
	}, nil
}

func MoveFile(fileUUID, srcDir, destDir string) (string, error) {
	srcPath, err := findByUUID(fileUUID, srcDir)
	if err != nil {
		return "", err
	}
	ext := filepath.Ext(srcPath)
	destPath := filepath.Join(destDir, fileUUID+ext)

	if err := copyFileInternal(srcPath, destPath); err != nil {
		return "", fmt.Errorf("failed to copy file: %w", err)
	}

	DeleteFile(srcPath)

	normalizedPath := strings.ReplaceAll(filepath.ToSlash(destPath), "\\", "/")
	return normalizedPath, nil
}
