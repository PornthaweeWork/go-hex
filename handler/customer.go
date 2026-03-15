package handler

import (
	"bank/service"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type customerHandler struct {
	custSrv service.CustomerService
}

func NewCustomerHandler(custSrv service.CustomerService) *customerHandler {
	return &customerHandler{custSrv: custSrv}
}

func (h *customerHandler) RegisterRoutes(app *fiber.App) {
	app.Get("/customers", h.GetCustomers)
	app.Get("/customer/:id", h.GetCustomer)
	app.Get("/customer/name/:name", h.GetCustomerByName)
	app.Post("/customer", h.AddCustomer)
}

func (h *customerHandler) GetCustomers(c *fiber.Ctx) error {
	customers, err := h.custSrv.GetCustomers()
	if err != nil {
		return handleError(c, err)
	}
	return c.JSON(customers)
}

func (h *customerHandler) GetCustomer(c *fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "invalid id"})
	}

	customer, err := h.custSrv.GetCustomer(id)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(customer)
}

func (h *customerHandler) GetCustomerByName(c *fiber.Ctx) error {
	name := c.Params("name")

	customer, err := h.custSrv.GetCustomerByName(name)
	if err != nil {
		return handleError(c, err)
	}

	return c.JSON(customer)
}

func (h *customerHandler) AddCustomer(c *fiber.Ctx) error {
	req := service.NewCustomerRequest{}
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	customer, err := h.custSrv.CreateCustomer(req)
	if err != nil {
		return handleError(c, err)
	}

	return c.Status(fiber.StatusCreated).JSON(customer)
}
