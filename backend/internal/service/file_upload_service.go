package service

import (
	"bufio"
	"bytes"
	"compress/gzip"
	"fmt"
	"io"
	"log"
	"mime"
	"os"
	"os/exec"
	"regexp"

	// "os"
	"filevault/internal/dto"
	"filevault/internal/events"
	"filevault/internal/repo"
	"filevault/internal/storage"
	"path/filepath"
	"strings"
	"time"
)

// Purpose of ProcessFileUpload:
// [Stream to Temp] → [Detect MIME] → [Validate PDF] → [Check Duplicate]
// → [Insert Metadata] → [Upload to MinIO] → [Extract Text]
// → [Compress + Save] → [Decompress + Index] → [Update Status]
// → [Notify SSE]
func ProcessFileUpload(filename string, size int64, uploadedAt time.Time, userID uint, originalName string) error {
	events.EventChannel <- fmt.Sprintf("Upload started for %s", filename)
	events.EventChannel <- fmt.Sprintf("File %s uploaded by user %d", filename, userID)
	events.EventChannel <- fmt.Sprintf("Processing %s...", filename)

	// Step 1: Stream file from MinIO
	in, err := storage.DownloadFromMinIO(filename)
	if err != nil {
		log.Println("Failed to stream from MinIO:", err)
		return fmt.Errorf("failed to stream from MinIO: %w", err)
	}
	defer in.Close()

	// Step 2: Write to temp file if needed
	tmpFile, err := os.CreateTemp("", "upload-*")
	if err != nil {
		return fmt.Errorf("failed to create temp file: %w", err)
	}
	defer os.Remove(tmpFile.Name())
	defer tmpFile.Close()

	_, err = io.Copy(tmpFile, in)
	if err != nil {
		return fmt.Errorf("failed to write temp file: %w", err)
	}

	// Step 3: Detect MIME type
	cleanName := strings.TrimSpace(originalName)
	ext := strings.ToLower(filepath.Ext(cleanName))
	mimeType := mime.TypeByExtension(ext)
	if mimeType == "" {
		switch ext {
		case ".csv":
			mimeType = "text/csv"
		case ".txt":
			mimeType = "text/plain"
		case ".pdf":
			mimeType = "application/pdf"
		default:
			mimeType = "application/octet-stream"
		}
	}
	mimeType = strings.Split(mimeType, ";")[0]
	mimeType = strings.TrimSpace(strings.ToLower(mimeType))
	log.Printf("Detected extension %s, resolved MIME type: %s", ext, mimeType)
	events.EventChannel <- fmt.Sprintf("Detected MIME type for %s: %s", filename, mimeType)

	// Step 4: Validate PDF structure
	if mimeType == "application/pdf" {
		rawBytes, err := os.ReadFile(tmpFile.Name())
		if err != nil || !IsValidPDF(rawBytes) {
			events.EventChannel <- fmt.Sprintf("Invalid PDF format for %s", filename)
			log.Println("Invalid PDF structure:", filename)
			return fmt.Errorf("invalid PDF structure")
		}
	}

	// Step 5: Fetch metadata and mark as processing
	fileMetadata, err := repo.GetFileByNameAndUser(filename, userID)
	if err != nil || fileMetadata == nil {
		log.Println("File metadata not found:", filename)
		return fmt.Errorf("file metadata not found for %s (user %d)", filename, userID)
	}
	_ = repo.UpdateFileStatus(fileMetadata.ID, "Processing")

	// Step 6: Skip image-only PDFs
	if mimeType == "application/pdf" && ShouldSkipExtraction(tmpFile.Name()) {
		log.Println("Skipping extraction: image-only PDF")
		events.EventChannel <- fmt.Sprintf("Image-only PDF detected: %s", filename)
		_ = repo.UpdateFileStatus(fileMetadata.ID, "ExtractionSkipped")
		events.EventChannel <- fmt.Sprintf("File %s processing completed", filename)
		return nil
	}

	// Step 7: Extract text
	text, err := ExtractTextFromFile(tmpFile.Name(), mimeType)
	if err != nil || len(strings.TrimSpace(text)) == 0 {
		if mimeType == "application/pdf" {
			text, err = ExtractTextWithPdftotext(tmpFile.Name())
			if err != nil || len(strings.TrimSpace(text)) == 0 {
				log.Println("Fallback extraction failed or empty:", err)
				events.EventChannel <- fmt.Sprintf("No extractable content found in %s", filename)
				_ = repo.UpdateFileStatus(fileMetadata.ID, "ExtractionSkipped")
				events.EventChannel <- fmt.Sprintf("File %s processing completed", filename)
				return nil
			}
		} else {
			events.EventChannel <- fmt.Sprintf("No extractable content found in %s", filename)
			_ = repo.UpdateFileStatus(fileMetadata.ID, "ExtractionSkipped")
			events.EventChannel <- fmt.Sprintf("File %s processing completed", filename)
			return nil
		}
	}

	events.EventChannel <- fmt.Sprintf("Text extracted from %s (%d characters)", filename, len(text))

	// Step 8: Normalize and compress
	cleaned := regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	cleaned = strings.ToLower(cleaned)

	var buf bytes.Buffer
	zw := gzip.NewWriter(&buf)
	_, err = zw.Write([]byte(cleaned))
	zw.Close()
	compressed := buf.Bytes()

	input := dto.FileContentDTO{
		FileID:        fileMetadata.ID,
		ExtractedText: compressed,
	}

	err = SaveExtractedText(input)
	if err != nil {
		log.Println("Failed to save extracted text:", err)
		_ = repo.UpdateFileStatus(fileMetadata.ID, "ExtractionFailed")
		events.EventChannel <- fmt.Sprintf("File %s processing completed", filename)
		return nil
	}

	// Step 9: Decompress and index
	zr, err := gzip.NewReader(bytes.NewReader(input.ExtractedText))
	if err != nil {
		log.Println("Failed to decompress:", err)
		return err
	}
	decompressed, _ := io.ReadAll(zr)
	zr.Close()

	text = string(decompressed)
	if len(text) > 1000000 {
		text = text[:1000000]
	}

	err = repo.UpdateSearchVector(input.FileID, text)
	if err != nil {
		log.Printf("Failed to update search vector for file %d: %v", input.FileID, err)
		return err
	}

	log.Printf("Search vector updated for file %d", fileMetadata.ID)
	err = repo.UpdateFileStatus(fileMetadata.ID, "Completed")
	if err != nil {
		log.Printf("Failed to update status to Completed for %s: %v", filename, err)
	}

	events.EventChannel <- fmt.Sprintf("File %s processing completed", filename)
	return nil
}

// IsDuplicateFile checks whether a file with the given filename already exists for the given user.
func IsDuplicateFile(filename string, userID uint) (bool, error) {
	existing, err := repo.GetFileByNameAndUser(filename, userID)
	if err != nil {
		return false, err
	}
	return existing != nil, nil
}

// FetchUserFiles retrieves all files uploaded by a specific user.
// Converts each file model into a FileResponse DTO for frontend consumption.
func FetchUserFiles(userID uint) ([]dto.FileResponse, error) {
	files, err := repo.GetFilesByUser(userID)
	if err != nil {
		return nil, err
	}

	var response []dto.FileResponse
	// Transform each file model into a DTO
	for _, f := range files {
		response = append(response, dto.FileResponse{
			ID:           f.ID,
			FileName:     f.FileName,
			OriginalName: f.OriginalName,
			FileType:     f.FileType,
			Size:         f.Size,
			Status:       f.Status,
			UploadTime:   f.UploadTime.Format("2006-01-02 15:04:05"),
		})
	}
	return response, nil
}

func IsValidPDF(data []byte) bool {
	if len(data) < 10 {
		return false
	}

	header := bytes.Index(data[:100], []byte("%PDF-"))
	if header != 0 {
		return false
	}

	if !bytes.Contains(data, []byte("%%EOF")) {
		return false
	}

	return true
}

func ExtractTextWithPdftotext(filePath string) (string, error) {
	cmd := exec.Command("pdftotext", filePath, "-")
	output, err := cmd.Output()
	if err != nil {
		return "", fmt.Errorf("pdftotext failed: %w", err)
	}
	return string(output), nil
}

func ExtractTextFromFile(filePath string, mimeType string) (string, error) {
	switch mimeType {
	case "application/pdf":
		return ExtractTextWithPdftotext(filePath)
	case "text/plain", "text/csv":
		return ExtractTextFromTXT(filePath)
	default:
		return "", fmt.Errorf("Unsupported MIME type: %s", mimeType)
	}
}

func ExtractTextFromTXT(filePath string) (string, error) {
	//Access the file
	f, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var builder strings.Builder
	//Read line by line
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		builder.WriteString(line)
		builder.WriteString(" ") // preserve word boundaries
	}
	if err := scanner.Err(); err != nil {
		return "", err
	}

	raw := builder.String()
	//Normalize whitespace
	cleaned := regexp.MustCompile(`\s+`).ReplaceAllString(raw, " ")
	return strings.ToLower(cleaned), nil
}

// checkPdfText runs pdftotext on the given PDF file and checks if the extracted text length exceeds 500 characters.
// Returns true if the PDF contains sufficient text content.
func checkPdfText(filePath string) bool {
	// Execute pdftotext and capture output
	cmd := exec.Command("pdftotext", filePath, "-")
	output, err := cmd.Output()
	//// Return true only if extraction succeeded and text length is meaningful
	return err == nil && len(strings.TrimSpace(string(output))) > 500
}

// checkPdfImages uses pdfimages -list to inspect the PDF for embedded images.
// Returns true if at least one image is found.
func checkPdfImages(filePath string) bool {
	cmd := exec.Command("pdfimages", "-list", filePath)
	output, err := cmd.Output()
	if err != nil {
		log.Printf("pdfimages failed for %s: %v", filePath, err)
		return false
	}

	lines := strings.Split(string(output), "\n")
	// Skip header line, count actual image entries
	return len(lines) > 1
}

func ShouldSkipExtraction(filePath string) bool {
	hasImages := checkPdfImages(filePath)
	hasText := checkPdfText(filePath)
	return hasImages && !hasText
}
