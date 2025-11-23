# Структура проекта Meal Planner на Golang

## Общая архитектура

```
meal-planner/
├── cmd/
│   └── api/
│       └── main.go              # Точка входа в приложение
├── internal/
│   ├── handlers/                # HTTP обработчики
│   │   ├── recipe_handler.go
│   │   ├── menu_handler.go
│   │   ├── shopping_handler.go
│   │   └── inventory_handler.go
│   ├── models/                  # Модели данных
│   │   ├── recipe.go
│   │   ├── menu.go
│   │   ├── shopping_list.go
│   │   └── inventory.go
│   ├── services/                # Бизнес-логика
│   │   ├── recipe_service.go
│   │   ├── menu_service.go
│   │   ├── shopping_service.go
│   │   └── inventory_service.go
│   ├── repository/              # Работа с БД
│   │   ├── recipe_repository.go
│   │   ├── menu_repository.go
│   │   ├── shopping_repository.go
│   │   └── inventory_repository.go
│   └── middleware/              # Middleware
│       ├── auth.go
│       └── cors.go
├── pkg/
│   ├── database/                # Подключение к БД
│   │   └── connection.go
│   └── utils/                   # Утилиты
│       └── response.go
├── migrations/                  # SQL миграции
├── configs/                     # Конфигурации
├── go.mod
├── go.sum
└── README.md
```

## Основные компоненты

### 1. Модели данных (internal/models/)

**Recipe (Рецепт)**
- ID, название, описание, время приготовления
- Список ингредиентов с количеством
- Шаги приготовления
- Категория, теги, изображение
- Рейтинг, количество порций

**Menu (Меню)**
- ID, дата, тип приема пищи (завтрак, обед, ужин)
- Связь с рецептом
- Количество порций
- Пользователь

**ShoppingList (Список покупок)**
- ID, дата создания
- Список продуктов с количеством
- Статус (активный, завершенный)
- Пользователь

**Inventory (Запасы)**
- ID, продукт
- Количество, единица измерения
- Дата добавления, срок годности
- Пользователь

### 2. API Endpoints

**Рецепты**
- `GET /api/recipes` - список рецептов
- `GET /api/recipes/:id` - детали рецепта
- `POST /api/recipes` - создание рецепта
- `PUT /api/recipes/:id` - обновление рецепта
- `DELETE /api/recipes/:id` - удаление рецепта

**Меню**
- `GET /api/menu` - меню на период
- `POST /api/menu` - добавление блюда в меню
- `PUT /api/menu/:id` - обновление меню
- `DELETE /api/menu/:id` - удаление из меню

**Списки покупок**
- `GET /api/shopping-lists` - списки покупок
- `POST /api/shopping-lists/generate` - генерация из меню
- `PUT /api/shopping-lists/:id` - обновление списка

**Запасы**
- `GET /api/inventory` - текущие запасы
- `POST /api/inventory` - добавление продукта
- `PUT /api/inventory/:id` - обновление количества
- `DELETE /api/inventory/:id` - удаление продукта

**Рекомендации**
- `GET /api/suggestions` - рецепты по доступным ингредиентам

### 3. Зависимости (go.mod)

```go
module meal-planner

go 1.21

require (
    github.com/gorilla/mux v1.8.0
    github.com/lib/pq v1.10.9
    github.com/golang-jwt/jwt v3.2.2+incompatible
    github.com/rs/cors v1.10.1
    golang.org/x/crypto v0.14.0
)
```

## Особенности реализации

1. **RESTful API** с четкой структурой эндпоинтов
2. **Слойная архитектура** для разделения ответственности
3. **Middleware** для аутентификации и CORS
4. **Миграции базы данных** для версионирования схемы
5. **Валидация данных** на уровне моделей
6. **Пагинация** для списков рецептов и меню
7. **Кэширование** для часто запрашиваемых данных