package structures

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func PanicsAndRecovery() {
	defer func() {
		r := recover()
		if r != nil {
			fmt.Println("Recovered from panic", r)
		}
	}()
	file, err := os.OpenFile("dummy.pdf", os.O_RDONLY, 0644)
	if err != nil {
		fmt.Println("Got error while opening file", err)
	}
	extension := strings.ToLower(filepath.Ext(file.Name()))
	if extension != ".pdf" {
		panic(fmt.Sprintf("File is in %v format, wanted .pdf", extension))
	}
}
