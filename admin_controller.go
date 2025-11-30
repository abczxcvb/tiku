package controllers

import (
	"tiku/models"
	"tiku/utils"

	"github.com/gofiber/fiber/v2"
	"gorm.io/gorm"
)

// TokenRequest 用于接收token请求的结构体
type TokenRequest struct {
	TokenType  string `json:"token_type"`
	TokenValue string `json:"token_value"`
}

// GetAllTokens 获取所有API tokens
func GetAllTokens(c *fiber.Ctx) error {
	// 验证管理员权限
	userID := c.Locals("userID").(int)
	var user models.User
	db := c.Locals("db").(*gorm.DB)
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "用户不存在",
		})
	}

	// 检查是否为管理员 (假设role字段为"admin")
	if user.Role != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "权限不足，需要管理员权限",
		})
	}

	tokens, err := utils.GetAllAPITokens()
	if err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "获取tokens失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data":    tokens,
	})
}

// SetToken 设置或更新API token
func SetToken(c *fiber.Ctx) error {
	// 验证管理员权限
	userID := c.Locals("userID").(int)
	var user models.User
	db := c.Locals("db").(*gorm.DB)
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "用户不存在",
		})
	}

	if user.Role != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "权限不足，需要管理员权限",
		})
	}

	var req TokenRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(fiber.Map{
			"error": "请求参数错误",
		})
	}

	if req.TokenType == "" || req.TokenValue == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "token_type和token_value不能为空",
		})
	}

	if err := utils.SetAPIToken(req.TokenType, req.TokenValue); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "设置token失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Token设置成功",
	})
}

// DeleteToken 删除API token
func DeleteToken(c *fiber.Ctx) error {
	// 验证管理员权限
	userID := c.Locals("userID").(int)
	var user models.User
	db := c.Locals("db").(*gorm.DB)
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "用户不存在",
		})
	}

	if user.Role != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "权限不足，需要管理员权限",
		})
	}

	tokenType := c.Params("tokenType")
	if tokenType == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "token_type不能为空",
		})
	}

	if err := utils.DeleteAPIToken(tokenType); err != nil {
		return c.Status(500).JSON(fiber.Map{
			"error": "删除token失败: " + err.Error(),
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"message": "Token删除成功",
	})
}

// GetToken 获取指定类型的API token
func GetToken(c *fiber.Ctx) error {
	// 验证管理员权限
	userID := c.Locals("userID").(int)
	var user models.User
	db := c.Locals("db").(*gorm.DB)
	if err := db.First(&user, userID).Error; err != nil {
		return c.Status(401).JSON(fiber.Map{
			"error": "用户不存在",
		})
	}

	if user.Role != "admin" {
		return c.Status(403).JSON(fiber.Map{
			"error": "权限不足，需要管理员权限",
		})
	}

	tokenType := c.Params("tokenType")
	if tokenType == "" {
		return c.Status(400).JSON(fiber.Map{
			"error": "token_type不能为空",
		})
	}

	tokenValue, err := utils.GetAPIToken(tokenType)
	if err != nil {
		return c.Status(404).JSON(fiber.Map{
			"error": "Token不存在",
		})
	}

	return c.JSON(fiber.Map{
		"success": true,
		"data": fiber.Map{
			"token_type":  tokenType,
			"token_value": tokenValue,
		},
	})
}