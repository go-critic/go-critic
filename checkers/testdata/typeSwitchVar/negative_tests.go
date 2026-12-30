package checker_test

func different(v, other interface{}) {
	switch x := v.(type) {
	case int:
		_ = x + other.(int)
		_, ok := v.(int)
		_ = ok
	case int32, int64:
		_ = v.(int32)
	case interface{ String() string }:
		_ = v.(interface{ Error() string })
	default:
		_ = v.(string)
	}
}

func shadowed(v, other interface{}) {
	switch x := v.(type) {
	case int:
		if x := 1; x > 0 {
			_ = v.(int)
		}
	case string:
		v := other
		_ = v.(string)
	case bool:
		_ = x
	}
}

func changed(v, other interface{}) {
	switch x := v.(type) {
	case int:
		x++
		_ = v.(int)
	case string:
		v = other
		_ = v.(string)
	case bool:
		x = false
		_ = v.(bool)
	case point:
		x.x = 1
		_ = v.(point)
	case byte:
		for v = range []int{1} {
			_ = v.(byte)
		}
	}
}

func expressions(a, b struct{ value interface{} }, next func() interface{}) {
	switch x := a.value.(type) {
	case int:
		a := b
		_ = x + a.value.(int)
	}
	switch x := next().(type) {
	case int:
		_ = x + next().(int)
	}
}
