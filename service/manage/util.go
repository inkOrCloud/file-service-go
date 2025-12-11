package manage

import "fmt"

func generatePath(userId int32, fileName string) string {
	randomPrefix := ""
	for i := range 8 {
		randomPrefix += string('a' + rune(i%26))
	}
	return fmt.Sprintf("/%d/%s/%s", userId, randomPrefix, fileName)
}
