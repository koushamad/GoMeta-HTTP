package annotated

// @model: User
// @table: users schema=public pk=id
// @http: GET /api/users
// @http: POST /api/users
// @policy: authenticated role=admin
type User struct {
	ID   uint   `json:"id"`
	Name string `json:"name"`
}

// @model: Product
// @table: products
type Product struct {
	ID    uint   `json:"id"`
	Title string `json:"title"`
}

// Regular struct without annotations
type Config struct {
	Host string
	Port int
}
