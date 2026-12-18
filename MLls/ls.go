package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

func main() {
	//fmt.Println("Hello from ajay")

	currentExecutingFilePath := os.Args[0]
	_ = currentExecutingFilePath
	var targetFolderName string

	// if . provided as argument or no argument is provided current dir is used to enumerate files
	if len(os.Args) == 1 || (len(os.Args) == 2 && os.Args[1] == ".") {
		targetFolderName = filepath.Dir(currentExecutingFilePath)
	} else {

		switch runtime.GOOS {
		case "windows":
			//fmt.Println("Running on Windows")

			PathParts := strings.Split(currentExecutingFilePath, ":")
			if len(PathParts) > 1 {
				targetFolderName = os.Args[1]
			} else {
				targetFolderName = currentExecutingFilePath + targetFolderName
			}

		case "linux":
			fmt.Println("Running on Linux")
		case "darwin":
			fmt.Println("Running on macOS")
		default:
			fmt.Println("Other operating system")
		}
	}

	//fmt.Println("target folder name", targetFolderName)
	filesList, error := os.ReadDir(targetFolderName)

	if error != nil {
		fmt.Println(error.Error())
		return
	}

	for i := 0; i < len(filesList); i++ {
		fmt.Println(filesList[i].Name())
	}

}
