package pkg

import "strconv"

func ToUint(s string) uint {
    i, _ := strconv.Atoi(s)
    if i < 0 {
        return 0
    }
    return uint(i)
}
