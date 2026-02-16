# 🌉 Express to Go: A Guide for Node.js Developers

Welcome! If you're coming from a **MERN/Express** background, this guide will help you understand this Go OAuth server by mapping its concepts to things you already know.

## 🗺️ Project Structure Mapping

| Go Directory / File | Express/Node Equivalent | Description |
| :--- | :--- | :--- |
| `cmd/server/main.go` | `server.js` / `app.js` | The entry point. Starts the server and connects to DB. |
| `internal/server/server.go` | `routes/index.js` | Where you define your routes and apply global middleware. |
| `internal/handler/` | `controllers/` | Handles HTTP requests, parses body, and sends responses. |
| `internal/service/` | `services/` | Contains "Business Logic" (e.g., "how do I issue a token?"). |
| `internal/repository/` | `models/` (Data Logic) | Direct database interactions (GORM). |
| `internal/models/` | `models/` (Schemas/Types) | Defines how your data looks (like Mongoose Schemas). |
| `internal/middleware/` | `middleware/` | Auth checks, logging, error handling. |
| `go.mod` | `package.json` | Project metadata and dependencies. |

---

## 🚀 Concept Comparison

### 1. Framework: Fiber vs. Express

We use **Fiber**, which was intentionally designed to feel like Express.

**Express:**

```javascript
app.get('/api/v1/health', (req, res) => {
  res.json({ status: 'healthy' });
});
```

**Fiber (in `server.go`):**

```go
app.Get("/health", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "status": "healthy",
    })
})
```

### 2. ORM: GORM vs. Mongoose

Since we refactored to GORM, it works almost exactly like Mongoose.

**Mongoose:**

```javascript
const user = await User.findOne({ email: 'test@example.com' });
```

**GORM (in `user_repository.go`):**

```go
var user models.User
err := r.db.First(&user, "email = ?", email).Error
```

### 3. Middleware

Middleware patterns are identical. They take a context and a `next()` function.

**Express:**

```javascript
const authMiddleware = (req, res, next) => {
  const token = req.headers.authorization;
  if (!token) return res.status(401).send();
  next();
};
```

**Fiber (in `internal/middleware/auth.go`):**

```go
func AuthMiddleware(jwtManager *utils.JWTManager) fiber.Handler {
    return func(c *fiber.Ctx) error {
        authHeader := c.Get("Authorization")
        if authHeader == "" {
            return c.Status(401).JSON(...)
        }
        return c.Next() // Same as next() in Express
    }
}
```

---

## 🏗️ The Three-Layer Architecture

In Node apps, we often put everything in the controller. In Go, we split it for better testing:

1.  **Handler (Controller)**: Validates input, calls the Service.
2.  **Service (Business Logic)**: Does the "heavy lifting" (e.g., hashing passwords, generating JWTs).
3.  **Repository (Database)**: Only talks to the DB.

Think of it as:
`Handler (Request)` -> `Service (Rules)` -> `Repository (Database)`

---

## 🔑 Key Differences to Watch For

### 1. Error Handling

In Node, you might use `try/catch`. In Go, errors are returned values.

-  **Express**: `try { ... } catch (err) { next(err) }`
-  **Go**: `if err != nil { return err }`

### 2. Pointers (`*` and `&`)

You'll see `*models.User` or `&user`.

-  `&user` is like passing an object by reference in JS.
-  If we change something in the Repository, the Service sees it too.

### 3. Dependency Injection

In Node, you might `require()` or `import` a database connection everywhere.
In Go, we "inject" it. We pass the `db` variable into the Repository constructor, then pass the Repository into the Service. This makes testing much easier!

---

## 🛠️ Common Commands

| Task | Node Command | Go Command |
| :--- | :--- | :--- |
| Install package | `npm install x` | `go get x` |
| Clean dependencies | `npm prune` | `go mod tidy` |
| Start Dev Server | `npm run dev` | `make run` |
| Build for Production | `npm run build` | `make build` |

---

## 📜 Summary for You

If you want to add a new feature (e.g., "User Posts"):

1.  Define the struct in `internal/models/post.go` (like a Schema).
2.  Add DB methods in `internal/repository/post_repository.go`.
3.  Add logic in `internal/service/post_service.go`.
4.  Add the endpoint in `internal/handler/post_handler.go`.
5.  Register the route in `internal/server/server.go`.

**Happy Coding! 🚀**
