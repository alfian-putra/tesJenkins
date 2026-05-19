package main

import (
	_ "fmt"
	"log"
	
	"github.com/gofiber/fiber/v3"
	"github.com/gofiber/fiber/v3/middleware/cors"
)
func main() {
	app := fiber.New()
	app.Use(cors.New())


	// https://blog.logrocket.com/routing-go-gorilla-mux/

	// /note 		GET 	get all note
	// /note/:id	POST	post one note
	// /note/:id	GET		get one note
	// /note/:id	UPDATE	update note
	// /note/:id	DELETE	delete note
	app.Get("/note", GetAll)
	app.Post("/note", PostOne)
	app.Get("/note/:id", GetById)
	app.Put("/note/:id", PutById)
	app.Delete("/note/:id", DeleteById)
	app.Get("/note/search/:src", GetSearch)


	log.Fatal(app.Listen(":5000"))
	// log.Fatal(http.ListenAndServe(":5000", r))
	// crudnote := NewCRUDNote()

	// n, err := crudnote.Search("dog")

	// if err!=nil {
	// 	fmt.Println(err.Error())
	// }else{
	// 	fmt.Println(n)
	// }
	// note := Note{DateCreated: "23:00 08/04/2026", DateModified: "23:00 08/04/2026", Content: "## Example"}

	// errCreate := crudnote.Create(note)
	// if errCreate!=nil {
	// 	fmt.Println(errCreate.Error())
	// }

	// all, errAll := crudnote.ReadAll()
	
	// if errAll!=nil {
	// 	fmt.Println(errAll.Error())
	// }

	// fmt.Println(all)

	// var index string;
	
	// for i,e := range *(all) {
	// 	fmt.Printf("%v : %s", i, e)
	// 	index = e.ID.Hex()
	// }

	// search, _ := crudnote.Read(index)

	// fmt.Println("=======")
	// fmt.Println(*search)

	// search.Content = "##New COntent !"

	// e:=crudnote.Update(index, *search)

	// if e!=nil {
	// 	fmt.Println(e.Error())
	// }

	// errClear := crudnote.Delete(index)

	// if errClear!=nil {
	// 	fmt.Println(errClear)
	// }
}