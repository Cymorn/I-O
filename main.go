package main

import (
	"fmt"
	"os"
	"io/ioutil"
)

func main() {
	file, err:= os.Create("Simon's file.txt")
	if err != nil {
		fmt.Println("Error creating file")
		return
	}
	defer file.Close()

	_, err= file.WriteString("for creating and writing files")
	if err != nil {
		fmt.Println("Error creating the text")
		return
	}

	fmt.Println("File created successfully")

	data, err:= ioutil.ReadFile("Simon's file.txt")
	if err != nil {
		fmt.Println("Error reading file")
		return
	}

	fmt.Println("File Content")
	fmt.Println(string(data))



}