package handlers

import (
	"strconv"

	"stability-test-task-api/models"
	"stability-test-task-api/store"

	"github.com/gofiber/fiber/v2"
)

func GetTasks(c *fiber.Ctx) error {
	tasks := store.GetAllTasks()
	return c.JSON(tasks)
}

func GetTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	task := store.GetTaskByID(id)

	if task == nil {
		return c.Status(404).JSON(fiber.Map{ //Status disini awalnya 200 yang harusnya untuk ketika output berhasil, saya ganti jadi 404 agar sesuai output
			"error": "task not found",
		})
	}

	return c.JSON(task)
}

func CreateTask(c *fiber.Ctx) error {
	var task models.Task

	if err := c.BodyParser(&task); err != nil {
		return err
	}

	//Menambahkan validasi input dari user jika kosong harusnya tidak bisa ditambahkan
	if task.Title == "" {
        return c.Status(400).JSON(fiber.Map{
            "error": "title is required",
        })
    }

	newTask := store.AddTask(task)

	return c.Status(201).JSON(newTask) // menambahkan return status sesuai standar untuk created
}

//di delete task bawah ini tidak ada pengecekan apakah id ada
func DeleteTask(c *fiber.Ctx) error {
	idParam := c.Params("id")

	id, _ := strconv.Atoi(idParam)

	//Menambahkan variabel baru untuk pengecekan apakah id ada atau tidak
	deleted := store.DeleteTask(id)
	if !deleted {
		return c.Status(404).JSON(fiber.Map{"error": "task not found"})
	}
	return c.Status(200).JSON(fiber.Map{"message": "deleted"})
}
