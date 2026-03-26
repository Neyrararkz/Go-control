package main

import "fmt"

type Student struct{
	name string
	age int 
}

type StudentManager struct {
	students []Student
}

func (sm *StudentManager) AddStudent (name string, age int) {
	student := Student{name: name, age: age}
	sm.students = append(sm.students, student)

	fmt.Println("Student added")
}

func (sm StudentManager) ShowStudents () {
	if len(sm.students) == 0 {
		fmt.Println("No students")
		return
	}
	for i, s := range sm.students {
		fmt.Println(i, s.name, s.age)
	}
}

func (sm StudentManager) FindStudent (name string) {
	for _, s := range sm.students {
		if s.name == name {
			fmt.Println("Found: ", s.name, s.age)
			return
		}
	}
	fmt.Println("Not found")
}

func (sm *StudentManager) DeleteStudent (index int) {
	sm.students = append(sm.students[:index], sm.students[index+1:]...)
	fmt.Println("Student deleted")
}

func main() {
	manager := StudentManager{}

	for {
		fmt.Println("\n1 — Add student")
		fmt.Println("2 — Show students")
		fmt.Println("3 — Find student")
		fmt.Println("4 — Delete student")
		fmt.Println("0 — Exit")

		var choice int
		fmt.Scanln(&choice)

		switch choice {
			case 1:
				var name string
				var age int 
				fmt.Println("Name: ")
				fmt.Scanln(&name)
				fmt.Println("Age: ")
				fmt.Scanln(&age)

				manager.AddStudent(name, age)
			case 2:
				manager.ShowStudents()
			case 3:
				var name string
				fmt.Println("Name: ")
				fmt.Scanln(&name)

				manager.FindStudent(name)
			case 4:
				var index int
				fmt.Println("Index: ")
				fmt.Scanln(&index)

				manager.DeleteStudent(index)
			case 0:
				return
			default:
				fmt.Println("Enter 1-4")
		}
	}

}