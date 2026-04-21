package main
import(
	"fmt"
	"os"
	"bufio"
	"strings"
)



type Book struct {
	Id               	int
	Name             	string
	Description 		string 
	Price 				float64
}


func DeleteBook(Library map[int] Book){
	fmt.Println("Enter the Id or number of book which u want to delete")
	var BookId int 
	fmt.Scanln(&BookId)
	book,exists := Library[BookId]
	if(exists){
		delete(Library,BookId)
		fmt.Println("Book successfully Deleted")
		fmt.Println("Here is your Delted Book")
		fmt.Printf("Id : %d , Name : %s , Description : %s , Price : %.2f\n", book.Id , book.Name , book.Description , book.Price)
	} else{
		fmt.Println("Book Not found")
	}
	
}

func FindById(Library map[int] Book){
	fmt.Println("Enter Book number ")
	var Bid int 
	fmt.Scanln(&Bid)
	book , exist := Library[Bid]
	if exist {
		fmt.Println("Here is your Book")
		fmt.Printf("Id : %d, Name : %s, Dsecription : %s, Price : %.2f'\n' ", book.Id,book.Name,book.Description,book.Price)
	} else{
		fmt.Println("Book Not Found ")
	}
}

func UpdateBook(Library map[int] Book){
	reader:= bufio.NewReader(os.Stdin)
	fmt.Println("Enter book number which book u want to update ")
	var Bid int 
	fmt.Scanln(&Bid)
	book,exist := Library[Bid]
	 if exist {
		fmt.Println("What do u want to update ")
		fmt.Println("1 . Name    2. Description   3. Price")
		var input int
		fmt.Scanln(&input)
		switch(input){
		case 1:
			fmt.Println("Enter the Name ")
			Newname,_ := reader.ReadString('\n')
			book.Name = Newname
			Library[Bid] = book
			fmt.Println("Book Name Updated successfuly ")
		case 2:
			fmt.Println("Enter the Description ")
			Newdesc,_ := reader.ReadString('\n')
			book.Name = Newdesc
			Library[Bid] = book
			fmt.Println("Book Description Updated successfuly ")
		case 3:
			fmt.Println("Enter the Price ")
			var Newprice float64
			fmt.Scanln(&Newprice)
			book.Price = Newprice
			Library[Bid] = book
			fmt.Println("Book Name Updated successfuly ")


			
		}

	 }

}

func AddBook() Book{
	reader := bufio.NewReader(os.Stdin)
	//Book number input
	fmt.Println("Enter book number...")
	var BookNumber int
	fmt.Scanln(&BookNumber)

	//Book name
	fmt.Println("Enter book name...")
    BookName, _ := reader.ReadString('\n')
	BookName = strings.TrimSpace(BookName)

	//Book Price
	fmt.Println("Enter Book price...")
	var BookPrice float64
	fmt.Scanln(&BookPrice)

	//Book Description
	fmt.Println("Enter the description of Book..")
	BookDescription , _ := reader.ReadString('\n')


	return Book{
		Id : 			BookNumber,
		Name :			BookName,
		Description :	BookDescription,
		Price : 		BookPrice,

	}
}

func UserAction(num int , Library(map[int] Book)) {
	switch(num){
	case 1:
		book := AddBook()
		Library[book.Id] = book
		fmt.Println("Book Added successfully")
	case 2:
		DeleteBook(Library)
	case 3:
		UpdateBook(Library)
	case 4:
		FindById(Library)

		
		default :
		fmt.Println("Enter correct input ....")
	}
	
}
func TakeInput() int{
	var ChoiceNumber int
	fmt.Scanln(&ChoiceNumber)
	return ChoiceNumber
}


func HomePage(){
	fmt.Println("")
	fmt.Println("Your Book management system")
	fmt.Println("")
	fmt.Println("1. ADD Book     2. DELETE BOOK")
	fmt.Println("3. Update Book  4. Find the Book")
	fmt.Println("0. Exist")
	fmt.Println("")
	fmt.Println("Which operation you want to perform")
	fmt.Println("Enter the valid number...(1,2,3,4)")
	fmt.Println("")
}

func NextChoice() {
	fmt.Println("Do You want to exist or not ?")
	fmt.Println("1. Yes      2. No")
	var userInput int
	fmt.Scanln(&userInput)
	switch(userInput){
	case 1:
		Endofprogram()
	case 2:
		HomePage()

	}
}

func Endofprogram(){
	fmt.Println("Thanks for using this inventotary system . ")
}
func main(){
	var Library = make(map[int]Book)

	fmt.Println("Here is inventory system project :-")
	for{
		HomePage()
		oprationNumber := TakeInput()
		if oprationNumber==0{
			Endofprogram()
			return 
		}
		UserAction(oprationNumber,Library)

	}
//  HomePage()
//  UserAction(oprationNumber,Library)
//  fmt.Println(Library)
 


}