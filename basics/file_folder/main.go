package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"time"
)

// //go:embed  .\embedfile.txt
var embedfile string

var (
	loc *time.Location
)

func init() {
	loc, _ = time.LoadLocation("Asia/Tehran")
}

const LOG_FILE_NAME = "./log_folder/myfile.txt"

func fileInfo(fileName string) {
	info, err := os.Stat(fileName)
	if err != nil {
		fmt.Printf("errrrrrrrrrrrrr %v", err)
	}
	fmt.Printf("file name %v,", info.Name())
	fmt.Printf("file size %v,", info.Size())
	fmt.Printf("file permission %v,", info.Mode())
	fmt.Printf("is dir %v;\n", info.IsDir())
}
func listAllFilesInFolder(folderPath string) {
	files, err := os.ReadDir(folderPath)
	if err != nil {
		fmt.Printf("folder does not exists or smth were wrong %v", err)
	}
	for _, f := range files {
		if f.IsDir() {
			fmt.Printf("the %v is a Directory\n", f.Name())
			continue
		}
		fileInfo(f.Name())
	}
}
func main() {
	//createAndWriteFile()
	fmt.Println(embedfile)
	fmt.Println("...............")
	//readContetnFile2()
	err := readAndWriteFile("new line \n")
	if err != nil {
		fmt.Printf("errrrrrrrrrrrrr %v", err)
	}
	fmt.Println("..................")
	err = checkExisFile(LOG_FILE_NAME)
	if err != nil {
		fmt.Println(err)
	}
	fmt.Println("..................")

	//fileInfo(LOG_FILE_NAME)
	listAllFilesInFolder(".")
	//os.Mkdir()
	//os.Chdir()
	//os.Chmod()
}
func checkExisFile(fileName string) error {
	fmt.Println("try to check file is exist")
	if _, err := os.OpenFile(fileName, os.O_CREATE|os.O_EXCL, fs.ModePerm); err != nil {
		return errors.New("file is exist")
	}
	return nil
}
func readAndWriteFile(msg string) error {
	fmt.Println("try to read & write file ")
	if file, err := os.OpenFile(LOG_FILE_NAME, os.O_CREATE|os.O_RDWR|os.O_APPEND, fs.ModePerm); err == nil {
		defer file.Close()
		file.WriteString(fmt.Sprintf("%v , %v", time.Now().In(loc), msg))
		bs := make([]byte, 30)
		file.Read(bs)
		fmt.Println(string(bs))
		fmt.Println(fmt.Sprintf("the file %v%v", LOG_FILE_NAME, " closed!"))
	} else {
		errors.New(fmt.Sprintf("file does not exists or can not open the file %v", LOG_FILE_NAME))
	}
	return nil
}
func readContetnFile2() {
	fmt.Println("read file ...")
	file, err := os.OpenFile(LOG_FILE_NAME, os.O_RDONLY, fs.ModePerm)
	if err != nil {
		fmt.Println("can not open the file myfile.txt")
	}
	defer file.Close()
	buffer, err1 := io.ReadAll(file)
	if err1 != nil {
		fmt.Println("can not open the file myfile.txt")
	}
	fmt.Println(string(buffer))
	fmt.Println("read the file and closed...")
}

func readContetnFile() {
	fmt.Println("read file ...")
	file, err := os.Open(LOG_FILE_NAME)
	if err != nil {
		fmt.Println("can not open the file myfile.txt")
	}
	defer file.Close()
	buffer, err1 := io.ReadAll(file)
	if err1 != nil {
		fmt.Println("can not open the file myfile.txt")
	}
	fmt.Println(string(buffer))
	fmt.Println("read the file and closed...")
}
func createAndWriteFile() {
	fmt.Println("create file ...")
	file, err := os.Create(LOG_FILE_NAME)
	if err != nil {
		fmt.Println("can not create file ...")
	}
	defer file.Close()
	file.Write([]byte("hi .this file created by go "))
	file.WriteString("the second line")
	io.WriteString(file, "third line io package")
	os.WriteFile("myfile2.txt", []byte("hi...."), 777)
	fmt.Println("file created and write smth ...")
}
