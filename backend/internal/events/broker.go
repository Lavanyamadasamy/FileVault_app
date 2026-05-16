package events

// EventChannel is a global string channel used for broadcasting server-side events.
// Controllers and background workers push messages into this channel,
// and the SSE handler listens to it and streams updates to connected clients.
//
// Example usage:
//   events.EventChannel <- "File uploaded successfully"
//   events.EventChannel <- "Processing started for report.pdf"
var EventChannel = make(chan string, 100)
