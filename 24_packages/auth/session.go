package auth

// extractSession is an unexported function that simulates the extraction of a session.
// Since it starts with a lowercase letter, it is not accessible from outside the auth package.
func extractSession() string {
	return "loggedin"
}

// It is an exported function that can be accessed from other packages.
// It calls the unexported extractSession function to get the session information.
func GetSession() string {
	return extractSession()
}
