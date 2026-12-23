package main

import "testing"

func TestProbe(t *testing.T) {
	skip(t)
	type cmds [][]string
	for name, cs := range map[string]cmds{
		"blmove last elem to new":   {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"BLMOVE", "a", "b", "LEFT", "LEFT", "1"}, {"TTL", "a"}, {"TTL", "b"}},
		"blmove src no ttl dst ttl": {{"RPUSH", "a", "1", "2"}, {"RPUSH", "b", "1"}, {"EXPIRE", "b", "100"}, {"BLMOVE", "a", "b", "LEFT", "LEFT", "1"}, {"TTL", "a"}, {"TTL", "b"}},
		"lmove same two elems":      {{"RPUSH", "a", "1", "2"}, {"EXPIRE", "a", "100"}, {"LMOVE", "a", "a", "LEFT", "RIGHT"}, {"LRANGE", "a", "0", "-1"}, {"TTL", "a"}},
		"lmove same no ttl":         {{"RPUSH", "a", "1"}, {"LMOVE", "a", "a", "RIGHT", "RIGHT"}, {"TTL", "a"}, {"LRANGE", "a", "0", "-1"}},
		"lmove right left same one": {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"LMOVE", "a", "a", "right", "Left"}, {"TTL", "a"}},
		"rpoplpush in multi":        {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"MULTI"}, {"RPOPLPUSH", "a", "a"}, {"TTL", "a"}, {"EXEC"}},
		"blmove in multi to other":  {{"RPUSH", "a", "1", "2"}, {"EXPIRE", "a", "100"}, {"MULTI"}, {"BLMOVE", "a", "b", "LEFT", "LEFT", "0"}, {"TTL", "b"}, {"EXEC"}},
		"lua lmove same":            {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"EVAL", "redis.call('LMOVE', 'a', 'a', 'LEFT', 'LEFT'); return redis.call('TTL', 'a')", "0"}},
		"missing src":               {{"RPUSH", "b", "1"}, {"EXPIRE", "b", "100"}, {"LMOVE", "a", "b", "LEFT", "LEFT"}, {"TTL", "b"}},
		"persist then blmove":       {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"PERSIST", "a"}, {"BLMOVE", "a", "a", "LEFT", "LEFT", "1"}, {"TTL", "a"}},
		"empty element":             {{"RPUSH", "a", ""}, {"EXPIRE", "a", "100"}, {"RPOPLPUSH", "a", "a"}, {"LLEN", "a"}, {"TTL", "a"}},
		"other db":                  {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"SELECT", "3"}, {"RPUSH", "a", "1"}, {"BLMOVE", "a", "a", "LEFT", "LEFT", "1"}, {"TTL", "a"}, {"SELECT", "0"}, {"TTL", "a"}},
		"brpoplpush to other":       {{"RPUSH", "a", "1"}, {"EXPIRE", "a", "100"}, {"BRPOPLPUSH", "a", "b", "1"}, {"EXISTS", "a"}, {"TTL", "b"}},
	} {
		t.Run(name, func(t *testing.T) {
			testRaw(t, func(c *client) {
				for _, a := range cs {
					c.Do(a[0], a[1:]...)
				}
			})
		})
	}
}
