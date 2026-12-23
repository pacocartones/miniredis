package main

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/alicebob/miniredis/v2/proto"
)

const rst = `return redis.call("RESTORE", KEYS[2], ARGV[1], redis.call("DUMP", KEYS[1]), unpack(ARGV, 2))`

func TestZZProbe(t *testing.T) {
	skip(t)
	cases := [][][]string{}
	add := func(cmds ...[]string) { cases = append(cases, cmds) }
	f := strings.Fields
	ev := func(a string) []string { return append([]string{"EVAL", rst, "2", "src", "k"}, f(a)...) }
	for _, o := range []string{"EXAT 1", "PXAT 1", "EXAT 2345678901", "PXAT 2345678901000", "EX 10", "PX 10000", "PERSIST", "EXAT 9223372036854775", "EX 9223372036", "EX 10000000000", "EXAT 0", "EXAT -1"} {
		add(f("SET k v EX 1000"), f("GETEX k "+o), f("EXISTS k"), f("TTL k"), f("SETNX k w"), f("TTL k"))
		add(f("SET k v"), f("GETEX k "+o), f("EXISTS k"), f("TTL k"))
	}
	add(f("GETEX missing EXAT 1"), f("RPUSH missing a"), f("TTL missing"))
	add(f("RPUSH k a"), f("GETEX k EXAT 1"), f("EXISTS k"))
	add(f("SET k v"), f("MULTI"), f("GETEX k EXAT 1"), f("EXISTS k"), f("EXEC"))
	add(f("SET k v"), []string{"EVAL", `return {redis.call("GETEX", "k", "EXAT", "1"), redis.call("EXISTS", "k")}`, "0"})
	add([]string{"SET", "k", ""}, f("GETEX k EXAT 1"), f("EXISTS k"))
	for _, o := range []string{"EXAT 1", "PXAT 1", "EXAT 1 GET", "EXAT 1 NX", "EXAT 1 XX", "EXAT 1 NX GET", "EXAT 1 IFEQ v", "EXAT 1 IFEQ no", "KEEPTTL", "EX 10", "EXAT 2345678901", "EX 10000000000"} {
		add(f("SET k w "+o), f("EXISTS k"), f("TTL k"), f("RPUSH k a"), f("TTL k"))
		add(f("SET k v EX 1000"), f("SET k w "+o), f("EXISTS k"), f("TTL k"), f("SETNX k z"), f("TTL k"), f("SET k y"), f("TTL k"))
	}
	add(f("RPUSH k a"), f("SET k w EXAT 1"), f("EXISTS k"), f("TYPE k"))
	for _, o := range []string{"0 REPLACE", "0", "5000000 REPLACE", "1 ABSTTL", "1 ABSTTL REPLACE", "0 ABSTTL REPLACE", "2345678901000 ABSTTL REPLACE", "10000000000000 REPLACE"} {
		add(f("SET src v"), ev(o), f("EXISTS k"), f("TTL k"), f("SETNX k z"), f("TTL k"))
		add(f("SET src v"), f("SET k old EX 1000"), ev(o), f("EXISTS k"), f("GET k"), f("TTL k"))
		add(f("SET src v"), f("RPUSH k a"), f("EXPIRE k 1000"), ev(o), f("TYPE k"), f("TTL k"))
	}
	add(f("SET k v EX 1000"), append([]string{"EVAL", rst, "2", "k", "k"}, f("0 REPLACE")...), f("GET k"), f("TTL k"))
	for _, s := range []string{`error("5% low")`, `error("100%")`, `error("%d %s %v %%")`, `error("%!")`, `error({err="ERR 5% low"})`, `return redis.error_reply("5% low")`, `return "5% low`, `return redis.call("INCR", "a%d", "x")`, `return redis.call("NO%d")`, `redis.pcall("SET", "s%d", "x"); return redis.call("INCR", "s%d")`, `error("plain")`, `return %d`, `return 5 %`, `x = "%d" y`} {
		add([]string{"EVAL", s, "0"})
	}
	add([]string{"SCRIPT", "LOAD", `return "5% low`})
	for _, cs := range cases {
		testRaw(t, func(c *client) {
			diff := "same"
			var out []string
			for _, cmd := range cs {
				r, _ := c.real.Do(cmd...)
				m, _ := c.mini.Do(cmd...)
				if r == m {
					out = append(out, fmt.Sprintf("%q=%q", strings.Join(cmd, " "), r))
				} else {
					diff = "DIFF"
					out = append(out, fmt.Sprintf("%q=REDIS %q MINI %q", strings.Join(cmd, " "), r, m))
				}
			}
			fmt.Println("PROBE", diff, strings.ReplaceAll(strings.Join(out, " | "), rst, "$rst"))
		})
	}
}

func TestZZWatch(t *testing.T) {
	skip(t)
	for _, prep := range []string{"", "SET k v"} {
		for _, cmd := range []string{"GETEX k EXAT 1", "SET k w EXAT 1", "GETEX k", "R 0 REPLACE", "R 1 ABSTTL REPLACE", "R 1 ABSTTL"} {
			testRaw2(t, func(a, b *client) {
				do := func(c *client, args ...string) (string, string) {
					r, _ := c.real.Do(args...)
					m, _ := c.mini.Do(args...)
					return r, m
				}
				do(a, "SET", "src", "v")
				if prep != "" {
					do(a, strings.Fields(prep)...)
				}
				do(a, "WATCH", "k")
				args := strings.Fields(cmd)
				if args[0] == "R" {
					args = append([]string{"EVAL", rst, "2", "src", "k"}, args[1:]...)
				}
				do(b, args...)
				do(a, "MULTI")
				do(a, "PING")
				r, m := do(a, "EXEC")
				d := "same"
				if r != m {
					d = "DIFF"
				}
				fmt.Printf("WATCH %s prep=%q cmd=%q redis=%q mini=%q\n", d, prep, cmd, r, m)
			})
		}
	}
}

func TestZZBoundary(t *testing.T) {
	for _, cmd := range []string{"GETEX k EXAT 99", "GETEX k EXAT 100", "GETEX k EXAT 101", "GETEX k PXAT 100001", "SET k w EXAT 99", "SET k w EXAT 100", "SET k w EXAT 101", "RESTORE k 100000 w ABSTTL REPLACE", "RESTORE k 100001 w ABSTTL REPLACE"} {
		s := miniredis.RunT(t)
		c, err := proto.Dial(s.Addr())
		if err != nil {
			t.Fatal(err)
		}
		s.SetTime(time.Unix(100, 0))
		s.Set("k", "v")
		r, _ := c.Do(strings.Fields(cmd)...)
		fmt.Printf("BOUNDARY %q reply=%q exists=%v ttl=%v", cmd, r, s.Exists("k"), s.TTL("k"))
		s.FastForward(time.Hour)
		fmt.Printf(" afterHour=%v\n", s.Exists("k"))
	}
}
