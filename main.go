package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

func main() {
	file, err := os.Open("messages.txt")
	if err != nil {
		fmt.Printf("failed to open file: %v", err)
		return
	}

	content := make([]byte, 8)

	for {
		n, err := file.Read(content)
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}

			fmt.Printf("failed to reading file: %v", err)
			return
		}

		if n > 0 {
			fmt.Printf("read: %s\n", content)
		}
	}

}
