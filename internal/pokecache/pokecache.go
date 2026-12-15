package pokecache

type Cache struct {
	requestCache map[string][]byte
}

func NewCache() *Cache {
	return &Cache{
		requestCache: make(map[string][]byte),
	}
}

func (c *Cache) Add(key string, val []byte) {
	c.requestCache[key] = val
}

func (c *Cache) Get(key string) ([]byte, bool) {
	val, ok := c.requestCache[key]
	return val, ok
}
