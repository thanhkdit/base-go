package helpers

import (
	"encoding/json"
	"github.com/PuerkitoBio/goquery"
	"log"
	"strconv"
	"strings"
	"time"
)

// FormatDate Convert date to string
func FormatDate(date time.Time) string {
	if date.IsZero() { // Kiểm tra nếu giá trị ngày là mặc định (rỗng)
		return ""
	}
	return date.Format("2006-01-02") // Định dạng ngày theo định dạng YYYY-MM-DD
}

// cleanJSONString cleans and prepares the input JSON string for unmarshalling
func cleanJSONString(input string) string {
	// Step 1: Replace \\\" with \"
	input = strings.ReplaceAll(input, "\\\"", "\"")
	// Step 2: Replace \\\\ with \\
	input = strings.ReplaceAll(input, "\\\\", "\\")
	return input
}

func FormatHtmlToJson(html string) string {
	// Input JSON string
	input := `[{\"key\":\"Mô tả\",\"value\":\"<ol><li>Chính sách nhé</li><li class=\\\"ql-indent-1\\\">chính sách 1</li><li class=\\\"ql-indent-1\\\">chính sách 2</li><li>Điều khoản hợp đồng</li><li class=\\\"ql-indent-1\\\">Đk 1</li><li class=\\\"ql-indent-1\\\">Đk 2</li><li>Trách nhiệm pháp lý</li><li class=\\\"ql-indent-1\\\">tn 1</li><li class=\\\"ql-indent-1\\\">tn2</li></ol>\"}]`

	// Clean and decode the JSON input string
	cleanInput := cleanJSONString(input)

	// Decode the input JSON to extract HTML content
	var inputData []map[string]string
	if err := json.Unmarshal([]byte(cleanInput), &inputData); err != nil {
		log.Fatalf("Failed to parse input JSON: %v", err)
	}

	// Extract the HTML content
	htmlContent := inputData[0]["value"]

	// Parse the HTML content using goquery
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(htmlContent))
	if err != nil {
		log.Fatalf("Failed to parse HTML: %v", err)
	}

	// Define the result structure
	type Section struct {
		Title string   `json:"title"`
		Items []string `json:"items"`
	}
	var result []Section

	// Process <ol> and <li> elements
	var currentSection *Section
	doc.Find("ol > li").Each(func(i int, sel *goquery.Selection) {
		// Check if the <li> has a class
		class, exists := sel.Attr("class")
		text := strings.TrimSpace(sel.Text())

		if !exists { // Top-level <li> (Title)
			if currentSection != nil {
				// Append the previous section to the result
				result = append(result, *currentSection)
			}
			// Create a new section
			currentSection = &Section{
				Title: text,
				Items: []string{},
			}
		} else if exists && strings.Contains(class, "ql-indent-1") {
			// Indented <li> (Sub-item)
			if currentSection != nil {
				currentSection.Items = append(currentSection.Items, text)
			}
		}
	})

	// Add the last section to the result
	if currentSection != nil {
		result = append(result, *currentSection)
	}

	// Convert result to JSON and print
	output, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		log.Fatalf("Failed to convert result to JSON: %v", err)
	}

	return string(output)
}

func ParseToUint(id string) (uint, error) {
	result, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(result), nil
}
