package main

import "fmt";

func main() {
	//var name type = value
	var name string = "Rahul";
	var age int;
	age = 25;
	var isStudent bool = true;
	var height float64 = 5.9;

	fmt.Println("My name is", name, "and I am", age, "years old.");
	fmt.Println("Am I a student?", isStudent);
	fmt.Println("My height is: ", height);

}