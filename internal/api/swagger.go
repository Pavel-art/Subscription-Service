package api

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// RegisterSwagger регистрирует эндпоинты для Swagger UI и OpenAPI спецификации.
func RegisterSwagger(r *gin.Engine) {
	r.GET("/openapi.json", func(c *gin.Context) {
		c.Data(http.StatusOK, "application/json; charset=utf-8", []byte(openAPISpecJSON))
	})

	r.GET("/swagger", func(c *gin.Context) {
		c.Data(http.StatusOK, "text/html; charset=utf-8", []byte(swaggerHTML))
	})
}

// Минимальная OpenAPI 3.0 спецификация для текущих эндпоинтов.
const openAPISpecJSON = `{
  "openapi": "3.0.3",
  "info": {
    "title": "Subscription Service API",
    "version": "1.0.0",
    "description": "API для управления подписками и расчета их стоимости."
  },
  "paths": {
    "/health": {
      "get": {
        "summary": "Health check",
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "status": {
                      "type": "string",
                      "example": "ok"
                    }
                  }
                }
              }
            }
          }
        }
      }
    },
    "/api/v1/subscriptions": {
      "post": {
        "summary": "Create subscription",
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/CreateSubscriptionRequest"
              }
            }
          }
        },
        "responses": {
          "201": {
            "description": "Created",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Subscription"
                }
              }
            }
          },
          "400": {
            "description": "Invalid request"
          },
          "500": {
            "description": "Internal error"
          }
        }
      },
      "get": {
        "summary": "Get all subscriptions",
        "parameters": [
          {
            "name": "page",
            "in": "query",
            "schema": {
              "type": "integer",
              "format": "int64",
              "default": 1,
              "example": 1
            }
          },
          {
            "name": "page_size",
            "in": "query",
            "schema": {
              "type": "integer",
              "format": "int64",
              "default": 20,
              "maximum": 100,
              "example": 20
            }
          },
          {
            "name": "user_id",
            "in": "query",
            "description": "Фильтр по пользователю (опционально)",
            "schema": {
              "type": "string",
              "format": "uuid",
              "example": "550e8400-e29b-41d4-a716-446655440000"
            }
          },
          {
            "name": "service_name",
            "in": "query",
            "description": "Фильтр по названию сервиса (опционально)",
            "schema": {
              "type": "string",
              "example": "Yandex Plus"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/GetAllResponse"
                }
              }
            }
          },
          "500": {
            "description": "Internal error"
          }
        }
      }
    },
    "/api/v1/subscriptions/{id}": {
      "get": {
        "summary": "Get subscription by ID",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string",
              "format": "uuid"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Subscription"
                }
              }
            }
          },
          "400": {
            "description": "Bad request"
          },
          "404": {
            "description": "Not found"
          }
        }
      },
      "put": {
        "summary": "Update subscription",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string",
              "format": "uuid"
            }
          }
        ],
        "requestBody": {
          "required": true,
          "content": {
            "application/json": {
              "schema": {
                "$ref": "#/components/schemas/UpdateSubscriptionRequest"
              }
            }
          }
        },
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "$ref": "#/components/schemas/Subscription"
                }
              }
            }
          },
          "400": {
            "description": "Bad request"
          },
          "404": {
            "description": "Not found"
          }
        }
      },
      "delete": {
        "summary": "Delete subscription",
        "parameters": [
          {
            "name": "id",
            "in": "path",
            "required": true,
            "schema": {
              "type": "string",
              "format": "uuid"
            }
          }
        ],
        "responses": {
          "204": {
            "description": "No Content"
          },
          "400": {
            "description": "Bad request"
          },
          "404": {
            "description": "Not found"
          }
        }
      }
    },
    "/api/v1/subscriptions/cost": {
      "get": {
        "summary": "Calculate total cost of subscriptions",
        "description": "Стоимость = price (за месяц) × число месяцев пересечения с периодом from–to. Для одной записи передайте subscription_id (поле id). Для всех подписок пользователя — user_id (поле user_id в записи).",
        "parameters": [
          {
            "name": "subscription_id",
            "in": "query",
            "description": "UUID подписки (поле id в GET /subscriptions/{id})",
            "schema": {
              "type": "string",
              "format": "uuid",
              "example": "2f8d086c-f831-4fe8-b051-10cba611e152"
            }
          },
          {
            "name": "user_id",
            "in": "query",
            "description": "UUID владельца (поле user_id в записи)",
            "schema": {
              "type": "string",
              "format": "uuid",
              "example": "550e8400-e29b-41d4-a716-446655440000"
            }
          },
          {
            "name": "service_name",
            "in": "query",
            "schema": {
              "type": "string",
              "example": "Yandex Plus"
            }
          },
          {
            "name": "from",
            "in": "query",
            "description": "Начало периода расчёта (пересечение с подпиской)",
            "schema": {
              "type": "string",
              "description": "Месяц и год, формат MM-YYYY",
              "example": "01-2025"
            }
          },
          {
            "name": "to",
            "in": "query",
            "description": "Конец периода расчёта (MM-YYYY)",
            "schema": {
              "type": "string",
              "example": "12-2025"
            }
          }
        ],
        "responses": {
          "200": {
            "description": "OK",
            "content": {
              "application/json": {
                "schema": {
                  "type": "object",
                  "properties": {
                    "total_cost": {
                      "type": "integer",
                      "format": "int64",
                      "description": "Сумма: price × месяцы пересечения с периодом from–to",
                      "example": 4788
                    },
                    "currency": {
                      "type": "string",
                      "example": "RUB"
                    }
                  }
                }
              }
            }
          },
          "400": {
            "description": "Bad request"
          },
          "500": {
            "description": "Internal error"
          }
        }
      }
    }
  },
  "components": {
    "schemas": {
      "Subscription": {
        "type": "object",
        "properties": {
          "id": {
            "type": "string",
            "format": "uuid",
            "example": "550e8400-e29b-41d4-a716-446655440001"
          },
          "service_name": {
            "type": "string",
            "example": "Yandex Plus"
          },
          "price": {
            "type": "integer",
            "format": "int64",
            "description": "Стоимость за один календарный месяц, RUB",
            "example": 399
          },
          "user_id": {
            "type": "string",
            "format": "uuid",
            "example": "550e8400-e29b-41d4-a716-446655440000"
          },
          "start_date": {
            "type": "string",
            "description": "Месяц и год начала, MM-YYYY",
            "example": "07-2025"
          },
          "end_date": {
            "type": "string",
            "description": "Месяц и год окончания, MM-YYYY",
            "nullable": true,
            "example": "12-2025"
          },
          "created_at": {
            "type": "string",
            "format": "date-time",
            "example": "2024-01-01T10:00:00Z"
          },
          "updated_at": {
            "type": "string",
            "format": "date-time",
            "example": "2024-01-01T10:00:00Z"
          }
        },
        "required": [
          "id",
          "service_name",
          "price",
          "user_id",
          "start_date",
          "created_at",
          "updated_at"
        ]
      },
      "CreateSubscriptionRequest": {
        "type": "object",
        "properties": {
          "service_name": {
            "type": "string",
            "example": "Yandex Plus"
          },
          "price": {
            "type": "integer",
            "format": "int64",
            "example": 400
          },
          "user_id": {
            "type": "string",
            "format": "uuid",
            "example": "60601fee-2bf1-4721-ae6f-7636e79a0cba"
          },
          "start_date": {
            "type": "string",
            "description": "Месяц и год начала, MM-YYYY",
            "example": "07-2025"
          },
          "end_date": {
            "type": "string",
            "description": "Месяц и год окончания, MM-YYYY",
            "nullable": true,
            "example": "12-2025"
          }
        },
        "required": [
          "service_name",
          "price",
          "user_id",
          "start_date"
        ],
        "example": {
          "service_name": "Yandex Plus",
          "price": 400,
          "user_id": "60601fee-2bf1-4721-ae6f-7636e79a0cba",
          "start_date": "07-2025"
        }
      },
      "UpdateSubscriptionRequest": {
        "type": "object",
        "properties": {
          "service_name": {
            "type": "string",
            "example": "Yandex Plus Premium"
          },
          "price": {
            "type": "integer",
            "format": "int64",
            "example": 599
          },
          "start_date": {
            "type": "string",
            "description": "MM-YYYY",
            "example": "08-2025"
          },
          "end_date": {
            "type": "string",
            "description": "MM-YYYY",
            "nullable": true,
            "example": "12-2025"
          }
        }
      },
      "GetAllResponse": {
        "type": "object",
        "properties": {
          "data": {
            "type": "array",
            "items": {
              "$ref": "#/components/schemas/Subscription"
            }
          },
          "pagination": {
            "$ref": "#/components/schemas/PaginationInfo"
          }
        }
      },
      "PaginationInfo": {
        "type": "object",
        "properties": {
          "page": {
            "type": "integer",
            "format": "int64",
            "example": 1
          },
          "page_size": {
            "type": "integer",
            "format": "int64",
            "example": 20
          },
          "total_count": {
            "type": "integer",
            "format": "int64",
            "example": 42
          },
          "total_pages": {
            "type": "integer",
            "format": "int64",
            "example": 3
          }
        }
      }
    }
  }
}
`

const swaggerHTML = `<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <title>Subscription Service API</title>
  <link rel="stylesheet" href="https://unpkg.com/swagger-ui-dist@5/swagger-ui.css" />
  <style>
    body { margin: 0; padding: 0; }
    #swagger-ui { width: 100%; height: 100vh; }
  </style>
</head>
<body>
  <div id="swagger-ui"></div>
  <script src="https://unpkg.com/swagger-ui-dist@5/swagger-ui-bundle.js"></script>
  <script>
    window.onload = () => {
      window.ui = SwaggerUIBundle({
        url: "/openapi.json",
        dom_id: "#swagger-ui"
      });
    };
  </script>
</body>
</html>
`
