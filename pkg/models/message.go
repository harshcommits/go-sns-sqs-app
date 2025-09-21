package models

// Message represents the structure of a message to be sent or received.
type Message struct {
    ID      string `json:"id"`
    Content string `json:"content"`
    // Add any additional fields as necessary
}