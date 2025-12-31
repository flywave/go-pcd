package pcd

import (
	"math"
	"unsafe"
)

type Point struct {
	X, Y, Z float32
	R       float32
}

func (p Point) DistanceTo(other Point) float32 {
	dx := p.X - other.X
	dy := p.Y - other.Y
	dz := p.Z - other.Z
	return float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
}

func (p Point) Add(other Point) Point {
	return Point{X: p.X + other.X, Y: p.Y + other.Y, Z: p.Z + other.Z}
}

func (p Point) Subtract(other Point) Point {
	return Point{X: p.X - other.X, Y: p.Y - other.Y, Z: p.Z - other.Z}
}

func (p Point) Scale(factor float32) Point {
	return Point{X: p.X * factor, Y: p.Y * factor, Z: p.Z * factor}
}

func (p Point) ToSlice() []float32 {
	return []float32{p.X, p.Y, p.Z, p.R}
}

type PointCloud struct {
	Points []Point
}

func (p *PointCloud) AddPoint(pt Point) {
	p.Points = append(p.Points, pt)
}

func (p *PointCloud) AddPoints(points []Point) {
	p.Points = append(p.Points, points...)
}

func (p *PointCloud) Count() int {
	return len(p.Points)
}

func (p *PointCloud) Clear() {
	p.Points = p.Points[:0]
}

func (p *PointCloud) GetBounds() (min, max Point) {
	if len(p.Points) == 0 {
		return Point{}, Point{}
	}
	min = p.Points[0]
	max = p.Points[0]
	for _, pt := range p.Points {
		if pt.X < min.X {
			min.X = pt.X
		}
		if pt.Y < min.Y {
			min.Y = pt.Y
		}
		if pt.Z < min.Z {
			min.Z = pt.Z
		}
		if pt.X > max.X {
			max.X = pt.X
		}
		if pt.Y > max.Y {
			max.Y = pt.Y
		}
		if pt.Z > max.Z {
			max.Z = pt.Z
		}
	}
	return min, max
}

func (p *PointCloud) GetCentroid() Point {
	if len(p.Points) == 0 {
		return Point{}
	}
	var sum Point
	for _, pt := range p.Points {
		sum.X += pt.X
		sum.Y += pt.Y
		sum.Z += pt.Z
	}
	n := float32(len(p.Points))
	return Point{X: sum.X / n, Y: sum.Y / n, Z: sum.Z / n}
}

func (p *PointCloud) Filter(predicate func(Point) bool) *PointCloud {
	filtered := &PointCloud{}
	for _, pt := range p.Points {
		if predicate(pt) {
			filtered.AddPoint(pt)
		}
	}
	return filtered
}

func (p *PointCloud) Transform(matrix [4][4]float32) *PointCloud {
	transformed := &PointCloud{}
	for _, pt := range p.Points {
		x := pt.X*matrix[0][0] + pt.Y*matrix[0][1] + pt.Z*matrix[0][2] + matrix[0][3]
		y := pt.X*matrix[1][0] + pt.Y*matrix[1][1] + pt.Z*matrix[1][2] + matrix[1][3]
		z := pt.X*matrix[2][0] + pt.Y*matrix[2][1] + pt.Z*matrix[2][2] + matrix[2][3]
		transformed.AddPoint(Point{X: x, Y: y, Z: z, R: pt.R})
	}
	return transformed
}

func (p *PointCloud) Clone() *PointCloud {
	clone := &PointCloud{Points: make([]Point, len(p.Points))}
	copy(clone.Points, p.Points)
	return clone
}

func (p *PointCloud) ToFloat32Slice() []float32 {
	data := make([]float32, 0, len(p.Points)*4)
	for _, pt := range p.Points {
		data = append(data, pt.X, pt.Y, pt.Z, pt.R)
	}
	return data
}

func ByteSliceAsFloat32Slice(b []byte) []float32 {
	n := len(b) / 4
	return unsafe.Slice((*float32)(unsafe.Pointer(&b[0])), n)
}

func Float32SliceAsByteSlice(f []float32) []byte {
	n := len(f) * 4
	return unsafe.Slice((*byte)(unsafe.Pointer(&f[0])), n)
}

func IsShadowing(b []byte, f []float32) bool {
	return uintptr(unsafe.Pointer(&f[0])) != uintptr(unsafe.Pointer(&b[0]))
}

func NewPointCloud() *PointCloud {
	return &PointCloud{Points: make([]Point, 0)}
}

func NewPointCloudFromFloat32Slice(data []float32) *PointCloud {
	pc := NewPointCloud()
	for i := 0; i < len(data); i += 4 {
		if i+3 < len(data) {
			pc.AddPoint(Point{
				X: data[i],
				Y: data[i+1],
				Z: data[i+2],
				R: data[i+3],
			})
		}
	}
	return pc
}

func CreateIdentityMatrix() [4][4]float32 {
	return [4][4]float32{
		{1, 0, 0, 0},
		{0, 1, 0, 0},
		{0, 0, 1, 0},
		{0, 0, 0, 1},
	}
}

func CreateTranslationMatrix(x, y, z float32) [4][4]float32 {
	return [4][4]float32{
		{1, 0, 0, x},
		{0, 1, 0, y},
		{0, 0, 1, z},
		{0, 0, 0, 1},
	}
}

func CreateScaleMatrix(sx, sy, sz float32) [4][4]float32 {
	return [4][4]float32{
		{sx, 0, 0, 0},
		{0, sy, 0, 0},
		{0, 0, sz, 0},
		{0, 0, 0, 1},
	}
}

func CreateRotationXMatrix(angle float32) [4][4]float32 {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))
	return [4][4]float32{
		{1, 0, 0, 0},
		{0, c, -s, 0},
		{0, s, c, 0},
		{0, 0, 0, 1},
	}
}

func CreateRotationYMatrix(angle float32) [4][4]float32 {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))
	return [4][4]float32{
		{c, 0, s, 0},
		{0, 1, 0, 0},
		{-s, 0, c, 0},
		{0, 0, 0, 1},
	}
}

func CreateRotationZMatrix(angle float32) [4][4]float32 {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))
	return [4][4]float32{
		{c, -s, 0, 0},
		{s, c, 0, 0},
		{0, 0, 1, 0},
		{0, 0, 0, 1},
	}
}

func MultiplyMatrices(a, b [4][4]float32) [4][4]float32 {
	var result [4][4]float32
	for i := 0; i < 4; i++ {
		for j := 0; j < 4; j++ {
			result[i][j] = a[i][0]*b[0][j] + a[i][1]*b[1][j] + a[i][2]*b[2][j] + a[i][3]*b[3][j]
		}
	}
	return result
}

func ComputeBoundingBox(min, max Point) [3][2]float32 {
	return [3][2]float32{
		{min.X, max.X},
		{min.Y, max.Y},
		{min.Z, max.Z},
	}
}

func ComputeVolume(min, max Point) float32 {
	return (max.X - min.X) * (max.Y - min.Y) * (max.Z - min.Z)
}

func ComputeDiagonal(min, max Point) float32 {
	dx := max.X - min.X
	dy := max.Y - min.Y
	dz := max.Z - min.Z
	return float32(math.Sqrt(float64(dx*dx + dy*dy + dz*dz)))
}
