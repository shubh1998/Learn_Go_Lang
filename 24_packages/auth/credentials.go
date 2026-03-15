package auth

import "fmt"

// export will work only for capitalized functions, variables, and types.
// So, we have to capitalize the first letter of the function name to make
// it accessible from other packages.
func LoginWithCredentials(username string, password string) {
	fmt.Println("login user using", username, password)
}
