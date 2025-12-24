package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/assoygo/CourseRegistry/registry"
)

func main() {
	reg := registry.Registry{
		Students: make(map[uint64]registry.Student),
	}

	// Initial data
	reg.AddStudent(registry.Student{ID: 1, Name: "Alice", Courses: []string{"Go", "Databases"}})
	reg.AddStudent(registry.Student{ID: 2, Name: "Bob", Courses: []string{"Go"}})
	reg.AddStudent(registry.Student{ID: 3, Name: "Charlie", Courses: []string{}})

	reader := bufio.NewReader(os.Stdin)

	for {
		fmt.Println("\n1. Add Student")
		fmt.Println("2. Enroll Course")
		fmt.Println("3. Remove Course")
		fmt.Println("4. List Students")
		fmt.Println("5. Course Statistics")
		fmt.Println("6. Exit")
		fmt.Print("Choose option: ")

		input, _ := reader.ReadString('\n')
		input = strings.TrimSpace(input)

		switch input {

		case "1":
			fmt.Print("Enter ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.ParseUint(strings.TrimSpace(idStr), 10, 64)

			fmt.Print("Enter name: ")
			name, _ := reader.ReadString('\n')

			reg.AddStudent(registry.Student{
				ID:      id,
				Name:    strings.TrimSpace(name),
				Courses: []string{},
			})

		case "2":
			fmt.Print("Student ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.ParseUint(strings.TrimSpace(idStr), 10, 64)

			fmt.Print("Course name: ")
			course, _ := reader.ReadString('\n')

			reg.EnrollCourse(id, strings.TrimSpace(course))

		case "3":
			fmt.Print("Student ID: ")
			idStr, _ := reader.ReadString('\n')
			id, _ := strconv.ParseUint(strings.TrimSpace(idStr), 10, 64)

			fmt.Print("Course name: ")
			course, _ := reader.ReadString('\n')

			reg.RemoveCourse(id, strings.TrimSpace(course))

		case "4":
			reg.ListStudents()

		case "5":
			stats := reg.CourseStatistics()
			for course, count := range stats {
				fmt.Printf("%s: %d students\n", course, count)
			}

		case "6":
			fmt.Println("Goodbye!")
			return

		default:
			fmt.Println("Invalid option")
		}
	}
}
