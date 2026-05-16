package service

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"io"
	"log"
	"os"
	"strings"

	"github.com/ledongthuc/pdf"
)

// ExtractText reads the file based on its type and returns its textual content.
// Supported types: .txt, .csv ,PDF .
func ExtractTextFromReader(reader io.Reader, mimeType string) (string, error) {
    switch strings.ToLower(mimeType) {
    case "text/plain", "text/csv":
        return extractTextFromStream(reader, mimeType)
    case "application/pdf":
        return extractTextFromPDFStream(reader)
    default:
        return "", fmt.Errorf("Unsupported MIME type: %s", mimeType)
    }
}

func extractTextFromStream(reader io.Reader, mimeType string) (string, error) {
    if mimeType == "text/plain" {
        // Just read the raw text
        data, err := io.ReadAll(reader)
        if err != nil {
            return "", err
        }
        return string(data), nil
    }

    if mimeType == "text/csv" {
        // Parse CSV rows
        csvReader := csv.NewReader(reader)
        var buffer bytes.Buffer

        for {
            record, err := csvReader.Read()
            if err == io.EOF {
                break
            }
            if err != nil {
                return "", err
            }
            buffer.WriteString(strings.Join(record, ", ") + "\n")
        }
        return buffer.String(), nil
    }

    return "", fmt.Errorf("Unsupported stream type: %s", mimeType)
}

func extractTextFromPDFStream(reader io.Reader) (string, error) {
    // Step 1: Buffer the stream into a temp file
    tmpFile, err := os.CreateTemp("", "minio-pdf-*.pdf")
    if err != nil {
        return "", fmt.Errorf("Failed to create temp file: %w", err)
    }
    defer os.Remove(tmpFile.Name()) // Clean up
    defer tmpFile.Close()

    _, err = io.Copy(tmpFile, reader)
    if err != nil {
        return "", fmt.Errorf("Failed to write PDF to temp file: %w", err)
    }

    // Step 2: Open and extract text using ledongthuc/pdf
    f, r, err := pdf.Open(tmpFile.Name())
    if err != nil {
        return "", fmt.Errorf("Failed to open PDF: %w", err)
    }
    defer f.Close()

    var buf bytes.Buffer
    totalPage := r.NumPage()
    for pageIndex := 1; pageIndex <= totalPage; pageIndex++ {
        page := r.Page(pageIndex)
        if page.V.IsNull() {
            continue
        }
        content, err := page.GetPlainText(nil)
        if err != nil {
            return "", fmt.Errorf("Failed to extract text from page %d: %w", pageIndex, err)
        }
        buf.WriteString(content)
    }

    log.Println("Final extracted PDF text:", buf.String())
    return buf.String(), nil
}


