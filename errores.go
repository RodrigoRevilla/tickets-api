package main

import "errors"

func errorsAs(err error, destino interface{}) bool {
	return errors.As(err, destino)
}
