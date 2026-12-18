package convert

import "strconv"

type SignedInteger interface {
	int8 | int16 | int32 | int64 | int
}

type UnsignedInteger interface {
	uint8 | uint16 | uint32 | uint64 | uint
}

type SignedFloat interface {
	float32 | float64
}

func SignedIntegerToStringD10[TInteger SignedInteger](number TInteger) string {
	return SignedIntegerToString(number, 10)
}

func SignedIntegerToString[TInteger SignedInteger](number TInteger, base int) string {
	return strconv.FormatInt(int64(number), base)
}

func UnsignedIntegerToStringD10[TUInteger UnsignedInteger](number TUInteger) string {
	return UnsignedIntegerToString(number, 10)
}

func UnsignedIntegerToString[TUInteger UnsignedInteger](number TUInteger, base int) string {
	return strconv.FormatUint(uint64(number), base)
}

func SignedFloatToStringD10[TFloat SignedFloat](number TFloat, prec int) string {
	return SignedFloatToString(number, 'f', prec)
}

func SignedFloatToString[TFloat SignedFloat](number TFloat, fmt byte, prec int) string {
	return strconv.FormatFloat(float64(number), fmt, prec, 64)
}

func BoolToString(b bool) string {
	if b {
		return "true"
	} else {
		return "false"
	}
}
