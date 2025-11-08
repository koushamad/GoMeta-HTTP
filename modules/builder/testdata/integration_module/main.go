package main

import (
	"fmt"

	"github.com/test/integration/handlers"
)

func main() {
	user := handlers.GetUser(1)
	fmt.Printf("User: ID=%d, Name=%s\n", user.ID, user.Name)
}
