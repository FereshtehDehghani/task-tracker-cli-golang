package main

import (
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)




type CmdFlags struct{
	Add string
	Del int
	Edit string
	Toggle int
	List bool
}

func NewCmdFlags() *CmdFlags{
	cf :=CmdFlags{}

	flag.StringVar(&cf.Add,"Add","","Add a new todo specify title")
	flag.StringVar(&cf.Edit,"Edit","","Edit todo specify title")
	flag.IntVar(&cf.Del,"Delecte",-1,"Specify a todo by index to delete")
	flag.IntVar(&cf.Toggle,"Toggle",-1,"Specify a todo by index to Toggle")
	flag.BoolVar(&cf.List,"List",false,"List all todos")

	flag.Parse()

	return &cf

}

func (cf *CmdFlags) Execute(todos *Todos){
	switch{
	case cf.List:
		todos.print()
    case cf.Add != "":
		todos.add(cf.Add)
	case cf.Edit != "":
		parts := strings.SplitN(cf.Edit,":",2)
		if len(parts) != 2{
			fmt.Println("Error invalid format for edit. Please use id:new_tile")
		}
		index,err := strconv.Atoi(parts[0])

		if err != nil{
			fmt.Println("Invalid index for edit!")
			os.Exit(1)
		}

		todos.edit(index,parts[1])
       		
	case cf.Toggle != -1:
		todos.toggle(cf.Toggle)
	case cf.Del != -1:	
	     todos.delete(cf.Del)	
	default:
		fmt.Print("Invalid command!")	 	
	}
}