package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Product struct {
	ID    int     `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
}
type UpdateProduct struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
}
type Todo struct {
	ID          int    `json:"id"`
	Title       string `json:"title" validate:"required,min=3,max=255"`
	Discription string `json:"discription" validate:"required,min=10,max=255"`
}
type StructurValidator struct {
	validate *validator.Validate
}

func (v *StructurValidator) Validate(data any) error {
	return v.validate.Struct(data)
}
func formatValidationErrors(err error) fiber.Map {
	errorsMap := fiber.Map{}
	var validationErrors validator.ValidationErrors
	if errors.As(err, &validationErrors) {
		for _, fieldError := range validationErrors {
			switch fieldError.Field() {
			case "Title":
				switch fieldError.Tag() {
				case "required":
					errorsMap["title"] = "Название обязательно"
				case "min":
					errorsMap["title"] = "Название должно содержать минимум 3 символа"
				case "max":
					errorsMap["title"] = "Название должно быть максимум 255 символов"
				}
			case "Discription":
				switch fieldError.Tag() {
				case "required":
					errorsMap["discription"] = "Описание обязательно"
				case "min":
					errorsMap["discription"] = "Описание должно содержать минимум 10 символов"
				case "max":
					errorsMap["discription"] = "Описание должно быть максимум 255 символов"
				}
			}
		}
	}
	return errorsMap
}

//
//var products = []Product{
//	{ID: 1, Name: "Apple", Price: 100},
//	{ID: 2, Name: "Banana", Price: 200},
//	{ID: 3, Name: "Orange", Price: 300},
//}

func main() {
	connString := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"))
	db, err := pgxpool.New(context.Background(), connString)
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	err = db.Ping(context.Background())
	if err != nil {
		log.Fatal("Error connecting to database")
	}
	log.Println("Connected to database")
	app := fiber.New(fiber.Config{
		StructValidator: &StructurValidator{validate: validator.New()},
	})
	app.Get("/", func(c fiber.Ctx) error {
		return c.SendString("Backend work")
	})
	app.Get("/todos", func(c fiber.Ctx) error {
		rows, err := db.Query(context.Background(),
			"SELECT id,title, discription FROM todos ORDER BY id")
		if err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Unable to fetch products",
			})
		}
		defer rows.Close()
		todos := make([]Todo, 0)
		for rows.Next() {
			var todo Todo
			err = rows.Scan(&todo.ID, &todo.Title, &todo.Discription)
			if err != nil {
				return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
					"error": "Unable to fetch products",
				})
			}
			todos = append(todos, todo)
		}
		if err = rows.Err(); err != nil {
			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
				"error": "Unable to fetch products",
			})
		}
		return c.JSON(todos)
	})
	//app.Get("/products", func(c fiber.Ctx) error {
	//	rows, err := db.Query(context.Background(),
	//		"SELECT id,name, price FROM products ORDER BY id")
	//	if err != nil {
	//		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//			"error": "Unable to fetch products",
	//		})
	//	}
	//	defer rows.Close()
	//	products := make([]Product, 0)
	//	for rows.Next() {
	//		var product Product
	//		err = rows.Scan(&product.ID, &product.Name, &product.Price)
	//		if err != nil {
	//			return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//				"error": "Unable to fetch products",
	//			})
	//		}
	//		products = append(products, product)
	//	}
	//	if err = rows.Err(); err != nil {
	//		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{
	//			"error": "Unable to fetch products",
	//		})
	//	}
	//	return c.JSON(products)
	//})
	app.Post("/todos", func(c fiber.Ctx) error {
		var todo Todo

		if err := c.Bind().Body(&todo); err != nil {
			var validationErrors validator.ValidationErrors
			if errors.As(err, &validationErrors) {
				return c.Status(400).JSON(fiber.Map{
					"error": formatValidationErrors(err),
				})
			}
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Invalid Json",
			})
		}
		err := db.QueryRow(context.Background(), `
	INSERT INTO todos (title, discription) VALUES ($1, $2)RETURNING id`,
			todo.Title,
			todo.Discription).Scan(&todo.ID)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Not found"})
		}
		return c.Status(fiber.StatusCreated).JSON(todo)
	})
	//app.Post("/products", func(c fiber.Ctx) error {
	//	var product Product
	//
	//	if err := c.Bind().Body(&product); err != nil {
	//		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	//			"error": err,
	//		})
	//	}
	//	err := db.QueryRow(context.Background(), `
	//INSERT INTO products (name, price) VALUES ($1, $2)RETURNING id`,
	//		product.Name,
	//		product.Price).Scan(&product.ID)
	//	if err != nil {
	//		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Not found"})
	//	}
	//	return c.Status(fiber.StatusCreated).JSON(product)
	//})
	app.Get("/products/:id", func(c fiber.Ctx) error {
		id := fiber.Params[int](c, "id")
		var product Product
		err := db.QueryRow(context.Background(), `
	SELECT id,name, price FROM products WHERE id = $1`, id).Scan(&product.ID, &product.Name, &product.Price)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Unable to fetch product",
			})
		}
		return c.JSON(product)
	})
	app.Put("/products/:id", func(c fiber.Ctx) error {
		id := fiber.Params[int](c, "id")
		var product Product
		if err := c.Bind().Body(&product); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
				"error": "Некорректные данные",
			})
		}
		err := db.QueryRow(context.Background(), `
			UPDATE products SET name = $1, price = $2 WHERE id = $3 RETURNING id, name, price`,
			product.Name, product.Price, id).Scan(&product.ID, &product.Name, &product.Price)
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(404).JSON(fiber.Map{
				"error": "Product not found",
			})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Unable to fetch product",
			})
		}
		return c.JSON(product)
	})
	app.Patch("/products/:id", func(c fiber.Ctx) error {
		id := fiber.Params[int](c, "id")
		var data UpdateProduct
		if err := c.Bind().Body(&data); err != nil {
			return c.Status(400).JSON(fiber.Map{
				"error": "Некорректные данные",
			})
		}
		var product Product
		err := db.QueryRow(context.Background(), `
			UPDATE products SET name = COALESCE($1,name), price = COALESCE($2,price) WHERE id = $3 RETURNING id, name, price`,
			data.Name, data.Price, id).Scan(&product.ID, &product.Name, &product.Price)
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(404).JSON(fiber.Map{
				"error": "Product not found",
			})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Unable to fetch product",
			})
		}
		return c.JSON(product)
	})
	app.Delete("/products/:id", func(c fiber.Ctx) error {
		id := fiber.Params[int](c, "id")
		var deleteID int

		err := db.QueryRow(context.Background(), `
			DELETE FROM products WHERE id = $1 RETURNING id`, id).Scan(&deleteID)
		if errors.Is(err, pgx.ErrNoRows) {
			return c.Status(404).JSON(fiber.Map{
				"error": "Product not found",
			})
		}
		if err != nil {
			return c.Status(500).JSON(fiber.Map{
				"error": "Unable to fetch product",
			})
		}
		return c.JSON(fiber.Map{
			"message": "Product deleted",
		})
	})
	//app.Delete("/products/:id", func(c fiber.Ctx) error {
	//	id := fiber.Params[int](c, "id")
	//	for i, product := range products {
	//		if product.ID == id {
	//			products = append(products[:i], products[i+1:]...)
	//			return c.JSON(fiber.Map{
	//				"message": "Product deleted",
	//			})
	//		}
	//	}
	//	return c.Status(404).JSON(fiber.Map{
	//		"message": "Product not found"})
	//})
	//app.Put("/products/:id", func(c fiber.Ctx) error {
	//	id := fiber.Params[int](c, "id")
	//	var newProduct Product
	//	if err := c.Bind().Body(&newProduct); err != nil {
	//		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	//			"error": "Некорректные данные",
	//		})
	//	}
	//	for i, product := range products {
	//		if product.ID == id {
	//			newProduct.ID = id
	//			products[i] = newProduct
	//			return c.JSON(newProduct)
	//		}
	//	}
	//	return c.Status(404).JSON(fiber.Map{
	//		"message": "Product not found"})
	//})
	//app.Patch("/products/:id", func(c fiber.Ctx) error {
	//	id := fiber.Params[int](c, "id")
	//	var data struct {
	//		Name  *string  `json:"name"`
	//		Price *float64 `json:"price"`
	//	}
	//	if err := c.Bind().Body(&data); err != nil {
	//		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{
	//			"error": "Некорректные данные",
	//		})
	//	}
	//	for i := range products {
	//		if products[i].ID == id {
	//			if data.Name != nil {
	//				products[i].Name = *data.Name
	//			}
	//			if data.Price != nil {
	//				products[i].Price = *data.Price
	//			}
	//			return c.JSON(products[i])
	//		}
	//	}
	//	return c.Status(404).JSON(fiber.Map{
	//		"message": "Product not found"})
	//})

	log.Fatal(app.Listen(":3000"))
}
