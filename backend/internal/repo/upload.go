package repo

import (
	"fmt"
	"io"
	"log"
	"os"
	"path/filepath"
)

// SaveChunk writes a single chunk to disk at the specified location
func SaveChunk(dir string, index int, chunk io.Reader) error {
	// Ensure chunk directory exists
	if err := os.MkdirAll(dir, os.ModePerm);
	 err != nil {
		log.Printf("Failed to create chunk directory: %v", err)
		return err
	}

	// Create chunk file: {index}.chunk
	chunkFile := filepath.Join(dir, fmt.Sprintf("%d.chunk", index))
	out, err := os.Create(chunkFile)
	if err != nil {
		log.Printf("Failed to create chunk file: %v", err)
		return err
	}
	defer out.Close()

	// Write chunk data to file
	if _, err := io.Copy(out, chunk); err != nil {
		log.Printf("Failed to write chunk data: %v", err)
		return err
	}

	return nil
}
