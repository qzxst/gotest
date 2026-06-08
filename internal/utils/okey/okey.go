package okey

import "fmt"

func Online(uid int64) string {
	return fmt.Sprintf("USER_ONLINE_%d", uid)
}
