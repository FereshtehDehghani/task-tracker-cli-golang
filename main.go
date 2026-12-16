package main

import "fmt"

func main(){
todos:=Todos{}

todos.add("Study english!")
todos.add("watch TV")

fmt.Printf("%+v\n\n",todos)
todos.delete(0)
fmt.Printf("%v",todos)

}