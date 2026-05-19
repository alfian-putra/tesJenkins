package main

import (
	"github.com/gofiber/fiber/v3"
)

// /note 		GET 	get all note
// /note/		POST	post one note
// /note/:id	GET		get one note
// /note/:id	UPDATE	update note
// /note/:id	DELETE	delete note

func GetAll(c fiber.Ctx) error {
	res, err := NewCRUDNote().ReadAll()

	if err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	return c.JSON(res)
}

func PostOne(c fiber.Ctx) error {
	note := new(Note)

	if err := c.Bind().JSON(note); err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	res := NewCRUDNote().Create(*note)

	if res != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":res.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "detail":"Create success"})
}

func GetById(c fiber.Ctx) error {
	id := c.Params("id")
	res, err := NewCRUDNote().Read(id)

	if err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	return c.JSON(res)
}

func PutById(c fiber.Ctx) error {
	id := c.Params("id")
	note := new(Note)

	if err := c.Bind().JSON(note); err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	err := NewCRUDNote().Update(id, *note)
	if err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "detail":"Update success"})
}

func DeleteById(c fiber.Ctx) error {
	id := c.Params("id")

	err := NewCRUDNote().Delete(id)

	if err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	return c.JSON(fiber.Map{"status": "success", "detail":"Deleted success"})
}

func GetSearch(c fiber.Ctx) error {
	search := c.Params("src")
	res, err := NewCRUDNote().Search(search)

	if err != nil {
		return c.JSON(fiber.Map{"status": "failed", "detail":err.Error()})
	}

	return c.JSON(res)
}