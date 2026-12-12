package exitcodes

const (
	NO_ERROR                 = 0
	HTTP_SERVER_FAILED_ERROR = iota
	HTTP_CLIENT_CONNECT_ERROR
	BAD_USER_NAME
)
