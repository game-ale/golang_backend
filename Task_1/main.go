package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)
var profile = map[string]int{}


func averageGradeCalculator() float32 {
	total := 0
	for _, value := range profile {
		total += value
	}
	return float32(total) / float32(len(profile))
}

func main() {
	fmt.Print("Input Name and Number of subjects you take: ")

	reader := bufio.NewReader(os.Stdin)


	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatal(err)
	}
	fields := strings.Fields(input)
	if len(fields) < 2 {
		log.Fatal("Invalid input. Please enter Your name and number of subjects.")
	}
	studentName := fields[0]
	subjects, err := strconv.Atoi(fields[1])
	if err != nil || subjects <= 0 {
		log.Fatal("Invalid number of subjects.")
	}

	for i := 0; i < subjects; i++ {
		for {
			fmt.Printf("Enter subject name and grade for subject #%d: ", i+1)
			line, _ := reader.ReadString('\n')
			inputFields := strings.Fields(line)

			if len(inputFields) < 2 {
				fmt.Println("Invalid input. Format: <subject> <grade>. Try again!")
				continue
			}

			subject := inputFields[0]
			grade, err := strconv.Atoi(inputFields[1])
			if err != nil {
				fmt.Println("Invalid grade. Must be a number.")
				continue
			}
			if grade < 0 || grade > 100 {
				fmt.Println("Grade must be between 0 and 100 inclusive. Try again.")
				continue
			}

			profile[subject] = grade
			break 
		}
	}

	
	fmt.Println("Student name: ", studentName)

	for key, value := range profile {
		fmt.Printf("Subject: %s, Grade: %d\n", key, value)
	}

	average := averageGradeCalculator()
	fmt.Println("Average result: ", average)
}