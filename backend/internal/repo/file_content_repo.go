package repo

import (
	"filevault/internal/db"
	"filevault/internal/dto"
	"filevault/internal/model"
	"fmt"
	"log"
	"strings"

	"gorm.io/gorm/clause"
)

// Save stores extracted text for a given file ID.
func SaveOrUpdateFileContent(content model.FileContent) error {
    return db.DB.Clauses(clause.OnConflict{
        Columns:   []clause.Column{{Name: "file_id"}},
        DoUpdates: clause.AssignmentColumns([]string{"extracted_text"}),
    }).Create(&content).Error
}


func SearchByText(query string, userID uint) ([]dto.SearchResultDTO, error) {
    // Sanitize and format query for tsquery
    formatted := strings.TrimSpace(query)
    formatted = strings.ReplaceAll(formatted, "'", "")
    formatted = strings.ToLower(formatted)

    // Tokenize for filename fallback
    tokens := strings.Fields(formatted)
    var likeClauses []string
    for _, token := range tokens {
        likeClauses = append(likeClauses, fmt.Sprintf("f.file_name ILIKE '%%%s%%'", token))
    }

    // Final SQL
	sql := fmt.Sprintf(`
    SELECT f.file_name, fc.extracted_text
    FROM files f
    LEFT JOIN file_contents fc ON f.id = fc.file_id
    WHERE f.user_id = %d AND (
        fc.search_vector @@ plainto_tsquery('english', '%s')
        OR f.file_name ILIKE '%%%s%%'
    )
`, userID, formatted, formatted)


    log.Println("Final SQL:", sql)

    // Runs the SQL query directly using GORM’s Raw() method.
    rows, err := db.DB.Raw(sql).Rows()
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    // Parse results
    var results []dto.SearchResultDTO
    for rows.Next() {
        var name, text string
        rows.Scan(&name, &text)
        results = append(results, dto.SearchResultDTO{
            FileName: name,
            Snippet:  text,
        })
    }
    if results == nil {
        results = []dto.SearchResultDTO{}
    }
    return results, nil
}
