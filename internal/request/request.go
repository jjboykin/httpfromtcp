package request

import (
	"bytes"
	"fmt"
	"io"
	"strings"
	"unicode"
)

const bufferSize int = 8

type RequestStatus int

const (
	requestInitialized RequestStatus = iota // 0
	requestCompleted                        // 1
)

type Request struct {
	RequestLine RequestLine
	State       RequestStatus
}

type RequestLine struct {
	HttpVersion   string
	RequestTarget string
	Method        string
}

func RequestFromReader(reader io.Reader) (*Request, error) {
	var req = Request{
		State: requestInitialized,
	}
	var readToIndex = 0 //This will keep track of how much data we've read from the io.Reader into the buffer.

	buf := make([]byte, bufferSize)

	for req.State != requestCompleted {
		progressMade := false

		if readToIndex == cap(buf) || readToIndex >= len(buf) {
			// Buffer is full, grow it
			newBuffer := make([]byte, len(buf), cap(buf)*2)
			copy(newBuffer, buf)
			buf = newBuffer
		}
		numBytesRead, err := reader.Read(buf[readToIndex:cap(buf)])
		if numBytesRead > 0 {
			readToIndex += numBytesRead
			buf = buf[:readToIndex]
			progressMade = true
		}

		numBytesParsed, perr := req.parse(buf)
		if perr != nil {
			return nil, perr
		}
		if numBytesParsed > 0 {
			// Shift the remaining data to the beginning of the buffer
			copy(buf, buf[numBytesParsed:])

			// Re-slice the buffer to remove the parsed data
			buf = buf[:len(buf)-numBytesParsed]
			readToIndex = readToIndex - numBytesParsed

			progressMade = true
		}

		if err == io.EOF {
			numBytesParsed, parseErr := req.parse(buf)
			if parseErr != nil {
				return nil, parseErr
			}
			if req.State != requestCompleted || numBytesParsed == 0 {
				return nil, fmt.Errorf("incomplete HTTP request: unexpected EOF")
			}
			break
		}

		if !progressMade {
			if err == nil {
				// Not at EOF, but no progress: avoid infinite loop!
				return nil, fmt.Errorf("stuck waiting for progress but none was made")
			}
		}

		if err != nil {
			return nil, err
		}
	}

	return &req, nil
}

func (r *Request) parse(data []byte) (int, error) {

	switch r.State {
	case requestInitialized:
		//If the state of the parser is "initialized", it should call parseRequestLine.
		line, numBytes, err := parseRequestLine(data)
		// If there is an error, it should just return the error.
		if err != nil {
			return 0, err
		}
		// If zero bytes are parsed, but no error is returned, it should return 0 and nil: it needs more data.
		if numBytes == 0 {
			return numBytes, nil
		}
		// If bytes are consumed successfully, it should update the .RequestLine field and change the state to "done".
		r.RequestLine = *line
		r.State = requestCompleted
		return numBytes, nil
	case requestCompleted:
		// If the state of the parser is "done", it should return an error that says something like "error: trying to read data in a done state"
		return 0, fmt.Errorf("error: trying to read data in a done state")
	default:
		// If the state is anything else, it should return an error that says something like "error: unknown state"
		return 0, fmt.Errorf("error: unknown state")
	}
}

func parseRequestLine(requestBody []byte) (*RequestLine, int, error) {
	var reqLine = RequestLine{}

	// Remember that newlines in HTTP are \r\n, not just \n.
	httpNewline := []byte("\r\n")
	index := bytes.Index(requestBody, httpNewline)

	if index == -1 {
		fmt.Println("HTTP newline not found in the byte string.")
		return &reqLine, 0, nil
	}

	// Extract the part of the byte string before the newline
	unparsedRequestLine := requestBody[:index]
	fmt.Printf("Parsed part: %s\n", unparsedRequestLine)

	// You can discard everything that comes after the request-line for now.
	//remainingPart := requestBody[index+len(httpNewline):]
	//fmt.Printf("Remaining part: %s\n", remainingPart)

	// There are always just 3 parts to the request line: strings.Split is your friend here.
	requestParts := strings.Split(string(unparsedRequestLine), " ")

	if len(requestParts) != 3 {
		return nil, 0, fmt.Errorf("invalid request line format: %s", unparsedRequestLine)
	}

	// Verify that the "method" part only contains capital alphabetic characters.
	if !isCapitalAlphabetic(requestParts[0]) {
		return nil, 0, fmt.Errorf("invalid HTTP method: %s", requestParts[0])
	}

	versionParts := strings.Split(requestParts[2], "/")
	if len(versionParts) != 2 || versionParts[0] != "HTTP" {
		return nil, 0, fmt.Errorf("unsupported HTTP version: %s", requestParts[2])
	}
	// Verify that the http version part is 1.1, extracted from the literal HTTP/1.1 format, as we only support HTTP/1.1 for now.
	if !strings.Contains(versionParts[1], "1.1") {
		return nil, 0, fmt.Errorf("unsupported HTTP version: %s", requestParts[2])
	}

	reqLine.Method = requestParts[0]
	reqLine.RequestTarget = requestParts[1]
	reqLine.HttpVersion = versionParts[1]

	return &reqLine, index + len(httpNewline), nil
}

func isCapitalAlphabetic(s string) bool {
	if len(s) == 0 {
		return false // Or true, depending on whether an empty string counts as "capital alphabetic"
	}
	for _, r := range s {
		if !unicode.IsUpper(r) {
			return false
		}
	}
	return true
}
