package main


func main(){
todos:=Todos{}
storage := NewStorage[Todos]("todos.json")
storage.Load(&todos)
todos.add("Study english!")
todos.add("watch TV")
todos.toggle(0)
todos.print()
storage.Save(todos)

}