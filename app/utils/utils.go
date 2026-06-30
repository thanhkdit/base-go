package utils

import (
	"bufio"
	"bytes"
	"database/sql"
	"encoding/json"
	"fmt"
	"go-base-api/core/middlewares/context_middlewares"
	"io"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
)

// Dd prints the provided data in a pretty-printed JSON format
//
// @param data: The data to be printed in JSON format.
// @return: None. The program will exit with a non-zero status
// after printing the data.
func Dd(data interface{}) {
	// Check if the data is of type *http.Response
	if resp, ok := data.(*http.Response); ok {
		// Read the response body
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("\u001B[38;5;214mError reading body: %v\n", err)
			os.Exit(1)
		}
		resp.Body.Close() // Close the body to prevent leaks

		// Attempt to parse the body as JSON
		var bodyData interface{}
		formattedBody := bodyBytes // Default to raw bytes
		if err := json.Unmarshal(bodyBytes, &bodyData); err == nil {
			// Successfully parsed as JSON
			formattedBody, err = json.MarshalIndent(bodyData, "", "  ")
			if err != nil {
				fmt.Printf("\u001B[38;5;214mError formatting body JSON: %v\n", err)
				os.Exit(1)
			}
		}

		// Build the debug map
		simplified := map[string]interface{}{
			"Status":     resp.Status,
			"StatusCode": resp.StatusCode,
			"Headers":    resp.Header,
			"Body":       json.RawMessage(formattedBody), // Embed as raw JSON
		}

		// Output the debug data
		jsonData, err := json.MarshalIndent(simplified, "", "  ")
		if err != nil {
			fmt.Printf("\u001B[38;5;214mError formatting debug data: %v\n", err)
			os.Exit(1)
		}

		fmt.Println("\u001B[38;5;214mDEBUG HTTP RESPONSE DATA:")

		scanner := bufio.NewScanner(bytes.NewReader(jsonData))
		for scanner.Scan() {
			fmt.Println("\u001B[38;5;214m" + scanner.Text() + "\u001B[0m")
		}
		os.Exit(1)
	}

	// For other types, try to marshal the data directly
	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		fmt.Printf("\u001B[38;5;214mDEBUG DATA (fallback): %+v\n", data)
		fmt.Printf("\u001B[38;5;214mError formatting data as JSON: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("\u001B[38;5;214mDEBUG DATA:")
	scanner := bufio.NewScanner(bytes.NewReader(jsonData))
	for scanner.Scan() {
		fmt.Println("\u001B[38;5;214m" + scanner.Text() + "\u001B[0m")
	}
	os.Exit(1)
}

func DumpRows(data *sql.Rows) {
	// Lấy danh sách tên cột
	columns, err := data.Columns()
	if err != nil {
		log.Fatalf("❌ Lỗi lấy cột: %v", err)
	}

	var results []map[string]interface{}

	for data.Next() {
		// Tạo mảng chứa giá trị của từng cột
		values := make([]interface{}, len(columns))
		valuePtrs := make([]interface{}, len(columns))

		for i := range values {
			valuePtrs[i] = &values[i]
		}

		// Đọc dòng hiện tại bằng RawBytes()
		if err := data.Scan(valuePtrs...); err != nil {
			log.Fatalf("❌ Lỗi lấy dữ liệu: %v", err)
		}

		// Chuyển từng giá trị thành map
		rowData := make(map[string]interface{})
		for i, colName := range columns {
			switch v := values[i].(type) {
			case []byte:
				rowData[colName] = string(v) // Convert dữ liệu binary thành string
			default:
				rowData[colName] = v
			}
		}

		results = append(results, rowData)
	}

	Dump(results)
}

// Dump converts the provided data into a JSON format with indentation
//
// @param data: The data (of any type) to be converted and printed.
// @return: None. The function prints the formatted data to the console.
func Dump(data interface{}, titles ...string) {
	if resp, ok := data.(*http.Response); ok {
		// Read the response body
		bodyBytes, err := io.ReadAll(resp.Body)
		if err != nil {
			fmt.Printf("\u001B[38;5;214mError reading body: %v\n", err)
		}
		resp.Body.Close() // Close the body to prevent leaks

		// Attempt to parse the body as JSON
		var bodyData interface{}
		formattedBody := bodyBytes // Default to raw bytes
		if err := json.Unmarshal(bodyBytes, &bodyData); err == nil {
			// Successfully parsed as JSON
			formattedBody, err = json.MarshalIndent(bodyData, "", "  ")
			if err != nil {
				fmt.Printf("\u001B[38;5;214mError formatting body JSON: %v\n", err)
			}
		}

		// Build the debug map
		simplified := map[string]interface{}{
			"Status":     resp.Status,
			"StatusCode": resp.StatusCode,
			"Headers":    resp.Header,
			"Body":       json.RawMessage(formattedBody), // Embed as raw JSON
		}

		// Output the debug data
		jsonData, err := json.MarshalIndent(simplified, "", "  ")
		if err != nil {
			fmt.Printf("\u001B[38;5;214mError formatting debug data: %v\n", err)
		}

		fmt.Println("\u001B[38;5;214mDEBUG HTTP RESPONSE DATA:")

		scanner := bufio.NewScanner(bytes.NewReader(jsonData))
		for scanner.Scan() {
			fmt.Println("\u001B[38;5;214m" + scanner.Text() + "\u001B[0m")
		}
	}

	// Convert data to JSON with indentation for better readability
	jsonData, err := json.MarshalIndent(data, "", "  ")
	fmt.Println("")
	if err != nil {
		fmt.Printf("\u001B[38;5;214mError formatting data: %v\n", err)
		os.Exit(1)
	}

	// Print the formatted data
	fmt.Println("\u001B[38;5;214mDEBUG DATA:")
	if len(titles) > 0 {
		title := titles[0]
		fmt.Println("\u001B[38;5;214m" + title + ":")
	}

	scanner := bufio.NewScanner(bytes.NewReader(jsonData))
	for scanner.Scan() {
		fmt.Println("\u001B[38;5;214m" + scanner.Text() + "\u001B[0m")
	}
}

// DdResponse is a utility function that prints the provided data as a JSON response
//
// @param c: The Gin context_middlewares used to send the response.
// @param data: The data to be printed in JSON format.
// @return: None. The function sends the data as a response and halts the request processing.
func DdResponse(data interface{}) {
	// Respond with the provided data in a pretty-printed JSON format
	c := context_middlewares.GetContextOnlyToTest()
	c.JSON(http.StatusOK, gin.H{
		"debug_data": data,
	})

	// Stop further request processing
	c.Abort()
}
