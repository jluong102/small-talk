package errortypes

type MessageValidationError string

func (this MessageValidationError) Error() string {
	return string(this)
}
