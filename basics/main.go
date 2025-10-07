package main
import "fmt"
/* basic go stuff i am writing */

func main(){
      fmt.Println("Hello")
	  var potato string
	  fmt.Print("Enter you name :")
	  fmt.Scanln(&potato)
	  fmt.Printf("hi , %s! I'm learning Go .\n" , potato)
}
