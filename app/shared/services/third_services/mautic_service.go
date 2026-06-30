package third_services

import (
	"bytes"
	"encoding/json"
	"fmt"
	"go-base-api/global"
	"io"
	"log"
	"net/http"
)

type MauticService struct {
	BaseURL  string
	Username string
	Password string
	Client   *http.Client
}

type MauticContact struct {
	Firstname          string `json:"firstname,omitempty"`
	Lastname           string `json:"lastname,omitempty"`
	Email              string `json:"email"`
	IpAddress          string `json:"ipAddress,omitempty"`
	Country            string `json:"country,omitempty"`
	OverwriteWithBlank bool   `json:"overwriteWithBlank,omitempty"`
}

type MauticContactResponse struct {
	Contact struct {
		ID          int                    `json:"id"`
		Fields      map[string]interface{} `json:"fields"`
		IsPublished bool                   `json:"isPublished"`
	} `json:"contact"`
}

type MauticSegmentResponse struct {
	Success bool `json:"success"`
}

// NewMauticService initializes the Mautic service with credentials from config
func NewMauticService() *MauticService {
	return &MauticService{
		BaseURL:  global.Config.Mautic.Url,
		Username: global.Config.Mautic.Username,
		Password: global.Config.Mautic.Password,
		Client:   &http.Client{},
	}
}

// CreateContact creates a new contact in Mautic
func (m *MauticService) CreateContact(contact MauticContact) (*MauticContactResponse, error) {
	// Prepare request body
	bodyData, err := json.Marshal(contact)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal contact data: %w", err)
	}

	// Create request
	url := fmt.Sprintf("%s/api/contacts/new", m.BaseURL)
	req, err := http.NewRequest("POST", url, bytes.NewBuffer(bodyData))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.SetBasicAuth(m.Username, m.Password)
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := m.Client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Mautic API error: %s", string(body))
		return nil, fmt.Errorf("mautic API returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var contactResp MauticContactResponse
	if err := json.Unmarshal(body, &contactResp); err != nil {
		return nil, fmt.Errorf("failed to unmarshal response: %w", err)
	}

	log.Printf("Successfully created contact in Mautic with ID: %d", contactResp.Contact.ID)
	return &contactResp, nil
}

// AddContactToSegment adds a contact to a specific segment in Mautic
func (m *MauticService) AddContactToSegment(segmentID uint, contactID int) error {
	// Create request
	url := fmt.Sprintf("%s/api/segments/%d/contact/%d/add", m.BaseURL, segmentID, contactID)
	req, err := http.NewRequest("POST", url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	// Set headers
	req.SetBasicAuth(m.Username, m.Password)
	req.Header.Set("Content-Type", "application/json")

	// Execute request
	resp, err := m.Client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Read response
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read response: %w", err)
	}

	// Check status code
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		log.Printf("Mautic API error: %s", string(body))
		return fmt.Errorf("mautic API returned status %d: %s", resp.StatusCode, string(body))
	}

	log.Printf("Successfully added contact %d to segment %d", contactID, segmentID)
	return nil
}
