package data

type INumeric interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func IsIntegerType[T INumeric]() bool { return T(1)/2 == 0 }
