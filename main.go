package main


func main(){
todos:=Todos{}
storage := NewStorage[Todos]("todos.json")
storage.Load(&todos)
storage.Save(todos)

}