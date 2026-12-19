package rule

import "time"

type Context struct {
	values map[string]any
}

func NewContext() *Context {
	return &Context{values: make(map[string]any)}
}

func (c *Context) Set(key string, value any) *Context {
	if c.values == nil {
		c.values = make(map[string]any)
	}
	c.values[key] = value
	return c
}

func (c *Context) Get(key string) (any, bool) {
	if c == nil || c.values == nil {
		return nil, false
	}
	value, ok := c.values[key]
	return value, ok
}

func (c *Context) Int(key string) (int, bool) {
	value, ok := c.Get(key)
	if !ok {
		return 0, false
	}
	number, ok := value.(int)
	return number, ok
}

func (c *Context) Ints(key string) []int {
	value, ok := c.Get(key)
	if !ok {
		return nil
	}
	values, ok := value.([]int)
	if !ok {
		return nil
	}
	result := make([]int, len(values))
	copy(result, values)
	return result
}

func (c *Context) Date(key string) (time.Time, bool) {
	value, ok := c.Get(key)
	if !ok {
		return time.Time{}, false
	}
	date, ok := value.(time.Time)
	return date, ok
}

func (c *Context) Dates(key string) []time.Time {
	value, ok := c.Get(key)
	if !ok {
		return nil
	}
	values, ok := value.([]time.Time)
	if !ok {
		return nil
	}
	result := make([]time.Time, len(values))
	copy(result, values)
	return result
}

func (c *Context) Bool(key string) bool {
	value, ok := c.Get(key)
	if !ok {
		return false
	}
	flag, _ := value.(bool)
	return flag
}

func (c *Context) String(key string) string {
	value, ok := c.Get(key)
	if !ok {
		return ""
	}
	text, _ := value.(string)
	return text
}

func (c *Context) Strings(key string) []string {
	value, ok := c.Get(key)
	if !ok {
		return nil
	}
	values, ok := value.([]string)
	if !ok {
		return nil
	}
	result := make([]string, len(values))
	copy(result, values)
	return result
}
