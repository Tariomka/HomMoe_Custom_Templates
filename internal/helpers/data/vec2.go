package data

import (
	"image"
	"math"
)

type Vec2[T INumeric] struct{ X, Y T }

func NewVec2[T INumeric](x, y T) Vec2[T] { return Vec2[T]{X: x, Y: y} }

func Vec2FromPoint[T INumeric](point image.Point) Vec2[T] {
	return Vec2[T]{X: T(point.X), Y: T(point.Y)}
}

// Vec2FromPolar returns the point at the given angle (radians) and radius from the origin.
func Vec2FromPolar(angle, radius float64) Vec2[float64] {
	return NewVec2(math.Cos(angle)*radius, math.Sin(angle)*radius)
}

func (this Vec2[T]) Transform[TNew INumeric]() Vec2[TNew] {
	return NewVec2(TNew(this.X), TNew(this.Y))
}

func (this Vec2[T]) Add(other Vec2[T]) Vec2[T] {
	this.X += other.X
	this.Y += other.Y
	return this
}

func (this Vec2[T]) Subtract(other Vec2[T]) Vec2[T] {
	this.X -= other.X
	this.Y -= other.Y
	return this
}

func (this Vec2[T]) MultiplyComponent(other Vec2[T]) Vec2[T] {
	this.X *= other.X
	this.Y *= other.Y
	return this
}

func (this Vec2[T]) MultiplyScalar(scalar T) Vec2[T] {
	this.X *= scalar
	this.Y *= scalar
	return this
}

func (this Vec2[T]) DivideComponent(other Vec2[T]) Vec2[T] {
	this.X /= other.X
	this.Y /= other.Y
	return this
}

func (this Vec2[T]) DivideScalar(scalar T) Vec2[T] {
	this.X /= scalar
	this.Y /= scalar
	return this
}

func (this Vec2[T]) Min(other Vec2[T]) Vec2[T] {
	this.X = min(this.X, other.X)
	this.Y = min(this.Y, other.Y)
	return this
}

func (this Vec2[T]) Max(other Vec2[T]) Vec2[T] {
	this.X = max(this.X, other.X)
	this.Y = max(this.Y, other.Y)
	return this
}

// Clamp holds both components inside [lowest, highest].
func (this Vec2[T]) Clamp(lowest, highest T) Vec2[T] {
	this.X = min(max(this.X, lowest), highest)
	this.Y = min(max(this.Y, lowest), highest)
	return this
}

// Round rounds both components to the nearest integer.
func (this Vec2[T]) Round() Vec2[T] {
	if IsIntegerType[T]() {
		return this
	}

	this.X = T(math.Round(float64(this.X)))
	this.Y = T(math.Round(float64(this.Y)))
	return this
}

func (this Vec2[T]) SquaredLength() T { return this.X*this.X + this.Y*this.Y }

func (this Vec2[T]) DotProduct(other Vec2[T]) T { return this.X*other.X + this.Y*other.Y }

func (this Vec2[T]) CrossProduct(other Vec2[T]) T { return this.X*other.Y - this.Y*other.X }

func (this Vec2[T]) Distance() float64 { return math.Hypot(float64(this.X), float64(this.Y)) }

// ChebyshevLength - aka Chebyshev norm - returns the larger of the two absolute components.
func (this Vec2[T]) ChebyshevLength() float64 {
	return max(math.Abs(float64(this.X)), math.Abs(float64(this.Y)))
}

// Angle returns the direction of the vector in radians: [math.Atan2] of Y and X.
func (this Vec2[T]) Angle() float64 { return math.Atan2(float64(this.Y), float64(this.X)) }

// RotateClockwise rotates the vector 90° clockwise: ( x, y ) → ( y, -x ).
func (this Vec2[T]) RotateClockwise() Vec2[T] { return NewVec2(this.Y, -this.X) }

func (this Vec2[T]) ToPoint() image.Point { return image.Pt(int(this.X), int(this.Y)) }

func (this Vec2[T]) ToPointRounded() image.Point {
	return NewVec2(math.Round(float64(this.X)), math.Round(float64(this.Y))).
		ToPoint()
}
