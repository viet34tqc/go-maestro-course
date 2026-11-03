package a12

type Config map[string]int

func Lookup(c Config, key string) (int, bool) { v, ok := c[key]; return v, ok }
