package main
import (
	"fmt"
	"math"
)

var a int = 4
var b string ="jimmy" 

var(
	c="fjsndffkln"
	d=12
)
const pi=3.14

func sample(a float32,b float32)(float64){
	return math.Trunc(float64(a+b)*1000)/1000
}
type User struct{
	name string
}

func (p User) Greet(){
	fmt.Println(p.name)
}

var scores [5] int

func main() {
	// b:="not Jimmy"
	fmt.Println("Hello,World")
	fmt.Println(sample(float32(a),pi))
	fmt.Println(pi)
	scores[1]=200
	fmt.Println(scores)
	mySlice:=[]int{10,20,30}
	mySlice=append(mySlice,23)
	mySlice2:=[] string{"Red","Yellow","Pink"}
	for index,value:=range mySlice2 {
		fmt.Printf("Index is %d and Value is %s\n",index,value)
	}
	fmt.Println(mySlice)
	user :=User{"Jane"}
	user.Greet()
}