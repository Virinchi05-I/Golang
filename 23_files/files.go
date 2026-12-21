package main

import (
	"fmt"
	"os"
)

func main() {

	// open the file

	/*
		f, err := os.Open("23_files/example.txt")
		if err != nil {
			fmt.Println(err)
			panic(err)
		}

		fileInfo, error := f.Stat()
		if error != nil {
			fmt.Println(err)
			panic(err)
		}

		fmt.Println("File name:", fileInfo.Name())
		fmt.Println("Is this a folder:", fileInfo.IsDir())
		fmt.Println("File size:", fileInfo.Size())
		fmt.Println("File permission:", fileInfo.Mode())
		fmt.Println("File modified at:", fileInfo.ModTime())
	*/

	// Read files and folder
	/*
		// file
		defer f.Close()

		buf := make([]byte, 10)

		buf := make([]byte, fileInfo.Size())
		d, e := f.Read(buf)
		if e != nil {
			fmt.Println(e)
			panic(e)
		}

		for i := 0; i < len(buf); i++ {
			println("data", d, string(buf[i]))
		}

		data, er := os.ReadFile("23_files/example.txt")
		if er != nil {
			panic(er)
		}

		fmt.Println(string(data))

		// folders

		dir, err := os.Open(".")
		defer dir.Close()

		fileI, errors := dir.ReadDir(20)
		if errors != nil {
			panic(errors)
		}
		for _, fi := range fileI {
			fmt.Println(fi.Name())
		}
	*/

	// create a file

	/*
		cFile, err2 := os.Create("23_files/example2.txt")
		if err2 != nil {
			panic(err2)
		}
		defer cFile.Close()

		cFile.WriteString("hi golang")
		cFile.WriteString("hi golang")

		cFile.WriteString("nice man")

		bytes := []byte("Hello Golang")
		cFile.Write(bytes)
	*/

	// read and write to another file

	/*
		sourceFile, err := os.Open("23_files/source-file.txt")

		if err != nil {
			panic(err)
		}

		defer sourceFile.Close()

		destFile, err := os.Create("23_files/destination-file.txt")
		if err != nil {
			panic(err)
		}

		defer destFile.Close()

		reader := bufio.NewReader(sourceFile)
		writer := bufio.NewWriter(destFile)

		for {
			b, err := reader.ReadByte()
			if err != nil {
				if err.Error() != "EOF" {
					panic(err)
				}

				break
			}

			e := writer.WriteByte(b)
			if e != nil {
				panic(e)
			}

		}

		writer.Flush()

		fmt.Println("written to new file successfully")
	*/

	// copy function

	// delete a file

	err := os.Remove("23_files/example2.txt")
	if err != nil {
		panic(err)
	}

	fmt.Println("file deleted successfully")
}
