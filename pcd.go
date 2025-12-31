package pcd

import (
	"bufio"
	"bytes"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	lzf "github.com/zhuyie/golzf"
)

var (
	ErrUnsupportPcdVersion   = errors.New("unsupport pcd version")
	ErrUnsupportPcdFieldSize = errors.New("unsupport pcd field size")
	ErrUnsupportPcdFieldType = errors.New("unsupport pcd field type")
	ErrUnsupportPcdDataType  = errors.New("unsupport pcd data type")
	ErrInvalidPcdFormat      = errors.New("invalid pcd format")
)

type Pcd struct {
	PointCloud
}

func (pcd *Pcd) Clone() *Pcd {
	return &Pcd{
		PointCloud: PointCloud{
			Points: append([]Point{}, pcd.Points...),
		},
	}
}

func (pcd *Pcd) IsValid() bool {
	return pcd != nil && len(pcd.Points) > 0
}

func (pcd *Pcd) GetStatistics() (min, max, avg, std Point) {
	if len(pcd.Points) == 0 {
		return
	}

	min = pcd.Points[0]
	max = pcd.Points[0]
	var sum Point

	for _, pt := range pcd.Points {
		if pt.X < min.X {
			min.X = pt.X
		}
		if pt.Y < min.Y {
			min.Y = pt.Y
		}
		if pt.Z < min.Z {
			min.Z = pt.Z
		}
		if pt.R < min.R {
			min.R = pt.R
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
		if pt.R > max.R {
			max.R = pt.R
		}

		sum.X += pt.X
		sum.Y += pt.Y
		sum.Z += pt.Z
		sum.R += pt.R
	}

	n := float32(len(pcd.Points))
	avg.X = sum.X / n
	avg.Y = sum.Y / n
	avg.Z = sum.Z / n
	avg.R = sum.R / n

	var variance Point
	for _, pt := range pcd.Points {
		dx := pt.X - avg.X
		dy := pt.Y - avg.Y
		dz := pt.Z - avg.Z
		dr := pt.R - avg.R
		variance.X += dx * dx
		variance.Y += dy * dy
		variance.Z += dz * dz
		variance.R += dr * dr
	}

	variance.X /= n
	variance.Y /= n
	variance.Z /= n
	variance.R /= n

	std.X = float32(math.Sqrt(float64(variance.X)))
	std.Y = float32(math.Sqrt(float64(variance.Y)))
	std.Z = float32(math.Sqrt(float64(variance.Z)))
	std.R = float32(math.Sqrt(float64(variance.R)))

	return
}

func (pcd *Pcd) FilterByBounds(minX, maxX, minY, maxY, minZ, maxZ float32) *Pcd {
	filtered := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}

	for _, pt := range pcd.Points {
		if pt.X >= minX && pt.X <= maxX &&
			pt.Y >= minY && pt.Y <= maxY &&
			pt.Z >= minZ && pt.Z <= maxZ {
			filtered.AddPoint(pt)
		}
	}

	return filtered
}

func (pcd *Pcd) FilterByIntensity(minR, maxR float32) *Pcd {
	filtered := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}

	for _, pt := range pcd.Points {
		if pt.R >= minR && pt.R <= maxR {
			filtered.AddPoint(pt)
		}
	}

	return filtered
}

func (pcd *Pcd) Downsample(step int) *Pcd {
	if step <= 1 {
		return pcd.Clone()
	}

	downsampled := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)/step),
		},
	}

	for i := 0; i < len(pcd.Points); i += step {
		downsampled.AddPoint(pcd.Points[i])
	}

	return downsampled
}

func (pcd *Pcd) VoxelDownsample(voxelSize float32) *Pcd {
	if voxelSize <= 0 {
		return pcd.Clone()
	}

	voxelMap := make(map[[3]int]Point)

	for _, pt := range pcd.Points {
		vx := int(math.Floor(float64(pt.X / voxelSize)))
		vy := int(math.Floor(float64(pt.Y / voxelSize)))
		vz := int(math.Floor(float64(pt.Z / voxelSize)))
		key := [3]int{vx, vy, vz}

		if existing, ok := voxelMap[key]; ok {
			if pt.R > existing.R {
				voxelMap[key] = pt
			}
		} else {
			voxelMap[key] = pt
		}
	}

	downsampled := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(voxelMap)),
		},
	}

	for _, pt := range voxelMap {
		downsampled.AddPoint(pt)
	}

	return downsampled
}

func (pcd *Pcd) Transform(matrix [4][4]float32) *Pcd {
	transformed := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		x := pt.X*matrix[0][0] + pt.Y*matrix[0][1] + pt.Z*matrix[0][2] + matrix[0][3]
		y := pt.X*matrix[1][0] + pt.Y*matrix[1][1] + pt.Z*matrix[1][2] + matrix[1][3]
		z := pt.X*matrix[2][0] + pt.Y*matrix[2][1] + pt.Z*matrix[2][2] + matrix[2][3]
		transformed.AddPoint(Point{X: x, Y: y, Z: z, R: pt.R})
	}

	return transformed
}

func (pcd *Pcd) Translate(dx, dy, dz float32) *Pcd {
	translated := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		translated.AddPoint(Point{
			X: pt.X + dx,
			Y: pt.Y + dy,
			Z: pt.Z + dz,
			R: pt.R,
		})
	}

	return translated
}

func (pcd *Pcd) Scale(sx, sy, sz float32) *Pcd {
	scaled := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		scaled.AddPoint(Point{
			X: pt.X * sx,
			Y: pt.Y * sy,
			Z: pt.Z * sz,
			R: pt.R,
		})
	}

	return scaled
}

func (pcd *Pcd) RotateX(angle float32) *Pcd {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))

	rotated := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		y := pt.Y*c - pt.Z*s
		z := pt.Y*s + pt.Z*c
		rotated.AddPoint(Point{X: pt.X, Y: y, Z: z, R: pt.R})
	}

	return rotated
}

func (pcd *Pcd) RotateY(angle float32) *Pcd {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))

	rotated := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		x := pt.X*c + pt.Z*s
		z := -pt.X*s + pt.Z*c
		rotated.AddPoint(Point{X: x, Y: pt.Y, Z: z, R: pt.R})
	}

	return rotated
}

func (pcd *Pcd) RotateZ(angle float32) *Pcd {
	c := float32(math.Cos(float64(angle)))
	s := float32(math.Sin(float64(angle)))

	rotated := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)),
		},
	}

	for _, pt := range pcd.Points {
		x := pt.X*c - pt.Y*s
		y := pt.X*s + pt.Y*c
		rotated.AddPoint(Point{X: x, Y: y, Z: pt.Z, R: pt.R})
	}

	return rotated
}

func (pcd *Pcd) Merge(other *Pcd) *Pcd {
	if pcd == nil {
		return other.Clone()
	}
	if other == nil {
		return pcd.Clone()
	}

	merged := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, len(pcd.Points)+len(other.Points)),
		},
	}

	merged.Points = append(merged.Points, pcd.Points...)
	merged.Points = append(merged.Points, other.Points...)

	return merged
}

func (pcd *Pcd) RemoveOutliers(meanK int, stdMultiplier float32) *Pcd {
	if len(pcd.Points) < meanK {
		return pcd.Clone()
	}

	filtered := &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}

	for i, pt := range pcd.Points {
		var sumDist float32
		var count int

		for j, other := range pcd.Points {
			if i == j {
				continue
			}

			dist := pt.DistanceTo(other)
			if dist < 10 {
				sumDist += dist
				count++
			}

			if count >= meanK {
				break
			}
		}

		if count > 0 {
			avgDist := sumDist / float32(count)
			if avgDist < stdMultiplier {
				filtered.AddPoint(pt)
			}
		}
	}

	return filtered
}

func (pcd *Pcd) SaveToFile(filename string) error {
	f, err := os.Create(filename)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer f.Close()

	return pcd.Encode(f)
}

func (pcd *Pcd) GetDimensions() (width, height, depth float32) {
	if len(pcd.Points) == 0 {
		return 0, 0, 0
	}

	min, max, _, _ := pcd.GetStatistics()
	width = max.X - min.X
	height = max.Y - min.Y
	depth = max.Z - min.Z

	return
}

func (pcd *Pcd) GetCentroid() Point {
	if len(pcd.Points) == 0 {
		return Point{}
	}

	var sum Point
	for _, pt := range pcd.Points {
		sum.X += pt.X
		sum.Y += pt.Y
		sum.Z += pt.Z
	}

	n := float32(len(pcd.Points))
	return Point{X: sum.X / n, Y: sum.Y / n, Z: sum.Z / n}
}

func DecodePcd(r io.Reader) (pcd *Pcd, err error) {
	bio := bufio.NewReader(r)
	var version string
	for {
		version, err = bio.ReadString('\n')
		if err != nil {
			return
		}
		if !strings.HasPrefix(version, "#") {
			break
		}
	}

	if !strings.HasPrefix(version, "VERSION 0.7") && !strings.HasPrefix(version, "VERSION .7") {
		return nil, ErrUnsupportPcdVersion
	}

	var headers = map[string][]string{}
	for i := 0; i < 9; i++ {
		header, err := bio.ReadString('\n')
		if err != nil {
			return nil, err
		}
		h := strings.Split(strings.TrimSuffix(header, "\n"), " ")
		if len(h) < 1 {
			return nil, ErrInvalidPcdFormat
		}
		headers[h[0]] = h[1:]
	}

	var fields = map[string]int{}
	for i, f := range headers["FIELDS"] {
		fields[f] = i
	}
	sizes, err := getIntHeaders(headers, "SIZE")
	if err != nil {
		return
	}
	if len(fields) != len(sizes) {
		return nil, ErrInvalidPcdFormat
	}

	types := headers["TYPE"]
	if len(fields) != len(types) {
		return nil, ErrInvalidPcdFormat
	}

	counts, err := getIntHeaders(headers, "COUNT")
	if err != nil {
		return
	}
	if len(fields) != len(counts) {
		return nil, ErrInvalidPcdFormat
	}

	if len(headers["DATA"]) != 1 {
		return nil, ErrInvalidPcdFormat
	}
	dataType := strings.ToLower(headers["DATA"][0])

	if len(headers["WIDTH"]) != 1 || len(headers["HEIGHT"]) != 1 {
		return nil, ErrInvalidPcdFormat
	}
	width, _ := strconv.Atoi(headers["WIDTH"][0])
	height, _ := strconv.Atoi(headers["HEIGHT"][0])

	pcd = &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0, width*height),
		},
	}
	switch dataType {
	case "binary":
		err = pcd.LoadBinPoints(bio, width, height, fields, sizes, counts, types)
		if err != nil {
			return
		}
	case "ascii":
		err = pcd.LoadAsciiPoints(bio, fields, sizes, counts, types)
		if err != nil {
			return
		}
	case "binary_compressed":
		err = pcd.LoadBinCompressedPoints(bio, width, height, fields, sizes, counts, types)
		if err != nil {
			return
		}
	default:
		return nil, ErrUnsupportPcdDataType
	}

	return
}

const (
	BinaryCompressedSize = 8
)

func (pcd *Pcd) LoadBinCompressedPoints(r io.Reader, width, height int, fields map[string]int, sizes, counts []int, types []string) (err error) {
	var nCompressed, nUncompressed int32
	if err := binary.Read(r, binary.LittleEndian, &nCompressed); err != nil {
		return err
	}
	if err := binary.Read(r, binary.LittleEndian, &nUncompressed); err != nil {
		return err
	}

	b := make([]byte, nCompressed)
	if _, err := io.ReadFull(r, b); err != nil {
		return err
	}

	dec := make([]byte, nUncompressed)
	n, err := lzf.Decompress(b[:nCompressed], dec)
	if err != nil {
		return err
	}
	if int(nUncompressed) != n {
		return errors.New("wrong uncompressed size")
	}
	tdata := make([]byte, len(dec))
	sizesSum := make([]int, len(sizes)+1)
	for i := 1; i < len(sizesSum); i++ {
		sizesSum[i] = sizesSum[i-1] + sizes[i-1]
	}
	rawsize := sizesSum[len(sizesSum)-1]
	var from, to int
	for i := 0; i < width; i++ {
		for j := range sizes {
			from = sizesSum[j]*width + i*sizes[j]
			to = i*rawsize + sizesSum[j]
			copy(tdata[to:to+sizes[j]], dec[from:from+sizes[j]])
		}
	}
	return pcd.LoadBinPoints(bytes.NewReader(tdata), width, height, fields, sizes, counts, types)
}

func (pcd *Pcd) LoadBinPoints(r io.Reader, width, height int, fields map[string]int, sizes, counts []int, types []string) (err error) {
	if err = checkfield(fields, sizes, counts, types, "x"); err != nil {
		return
	}
	if err = checkfield(fields, sizes, counts, types, "y"); err != nil {
		return
	}
	if err = checkfield(fields, sizes, counts, types, "z"); err != nil {
		return
	}

	xi, xb, xe := getfieldIndexAndOffset(fields, sizes, counts, "x")
	yi, yb, ye := getfieldIndexAndOffset(fields, sizes, counts, "y")
	zi, zb, ze := getfieldIndexAndOffset(fields, sizes, counts, "z")

	if !(xi >= 0 && yi >= 0 && zi >= 0) {
		return ErrInvalidPcdFormat
	}

	var w int
	for i := range counts {
		w += counts[i] * sizes[i]
	}
	bs := make([]byte, w)
	spliter := make([]byte, 1)
	var x, y, z float32
	for i1 := 0; i1 < height; i1++ {
		for i2 := 0; i2 < width; i2++ {
			_, err = io.ReadFull(r, bs)
			if err != nil {
				if errors.Is(io.EOF, err) {
					break
				}
				return err
			}
			x = math.Float32frombits(binary.LittleEndian.Uint32(bs[xb:xe]))
			y = math.Float32frombits(binary.LittleEndian.Uint32(bs[yb:ye]))
			z = math.Float32frombits(binary.LittleEndian.Uint32(bs[zb:ze]))
			pcd.AddPoint(Point{
				X: x,
				Y: y,
				Z: z,
				R: 1,
			})
			// fmt.Printf("raw: %x-%x-%x,x: %.2f, y: %.2f, z: %.2f\n", bs[xb:xe], bs[yb:ye], bs[zb:ze], x, y, z)
		}
		r.Read(spliter)
	}

	return nil
}

func (pcd *Pcd) LoadAsciiPoints(r *bufio.Reader, fields map[string]int, sizes, counts []int, types []string) error {
	var fs []float64
	var err error
	xi, _, _ := getfieldIndexAndOffset(fields, sizes, counts, "x")
	yi, _, _ := getfieldIndexAndOffset(fields, sizes, counts, "y")
	zi, _, _ := getfieldIndexAndOffset(fields, sizes, counts, "z")
	if !(xi >= 0 && yi >= 0 && zi >= 0) {
		return ErrInvalidPcdFormat
	}
	var l int
	for _, i := range counts {
		l += i
	}
	fs = make([]float64, l)
	for {
		fs = fs[:0]
		err = AsciiGetFloats(r, &fs)
		if err != nil {
			if errors.Is(io.EOF, err) {
				break
			}
			return err
		}
		if len(fs) != l {
			return ErrInvalidPcdFormat
		}

		pcd.AddPoint(Point{
			X: float32(fs[xi]),
			Y: float32(fs[yi]),
			Z: float32(fs[zi]),
			R: 1,
		})

	}
	return nil
}

func (pcd *Pcd) Encode(w io.Writer) error {
	if pcd == nil {
		return errors.New("pcd is nil")
	}

	byf := bytes.NewBuffer(make([]byte, 0, 120))
	byf.WriteString("# .PCD v0.7 - Point Cloud Data file format\n")
	byf.WriteString("VERSION 0.7\n")
	byf.WriteString("FIELDS x y z intensity\n")
	byf.WriteString("SIZE 4 4 4 4\n")
	byf.WriteString("TYPE F F F F\n")
	byf.WriteString("COUNT 1 1 1 1\n")
	byf.WriteString(fmt.Sprintf("WIDTH %d\n", len(pcd.Points)))
	byf.WriteString("HEIGHT 1\n")
	byf.WriteString("VIEWPOINT 0 0 0 1 0 0 0\n")
	byf.WriteString(fmt.Sprintf("POINTS %d\n", len(pcd.Points)))
	byf.WriteString("DATA binary\n")
	// fmt.Print(byf.String())
	_, err := w.Write(byf.Bytes())
	if err != nil {
		return err
	}
	for _, p := range pcd.Points {
		pio := bytes.NewBuffer(make([]byte, 0, 16))
		binary.Write(pio, binary.LittleEndian, p.X)
		binary.Write(pio, binary.LittleEndian, p.Y)
		binary.Write(pio, binary.LittleEndian, p.Z)
		binary.Write(pio, binary.LittleEndian, p.R)
		_, err := w.Write(pio.Bytes())
		if err != nil {
			return err
		}
	}
	return nil
}

func (pcd *Pcd) PointCount() int {
	return len(pcd.Points)
}

// precision 精度, 越大时，精度越高， 1则精度为m2
func (pcd *Pcd) XYArea(precision float32) float32 {
	areas := make(map[int]map[int]bool)
	var x, y, sum int
	var l map[int]bool
	var ok bool
	for _, p := range pcd.Points {
		x = int(p.X * precision)
		y = int(p.Y * precision)
		l, ok = areas[x]
		if !ok {
			areas[x] = make(map[int]bool)
			l = areas[x]
		}
		l[y] = true
	}
	for _, l := range areas {
		for range l {
			sum++
		}
	}
	return float32(sum) / precision / precision
}

func (pcd *Pcd) XYAreaPointCount(cx, cy, cz, height, width, depth, rx float32) int {
	var count int
	var sin, cos, x64, y64, d1, d2 float64
	var cx64, cy64 = float64(cx), float64(cy)
	var width64, height64 = float64(width), float64(height)
	for _, p := range pcd.Points {
		if p.Z > cz+depth/2 || p.Z < cz-depth/2 {
			continue
		}
		x64, y64 = float64(p.X), float64(p.Y)
		sin = math.Sin(float64(rx))
		cos = math.Cos(float64(rx))
		d1 = math.Abs(-sin*x64 + cos*y64 + (sin*cx64 - cos*cy64))
		sin = math.Sin(float64(rx + math.Pi/2))
		cos = math.Cos(float64(rx + math.Pi/2))
		d2 = math.Abs(-sin*x64 + cos*y64 + (sin*cx64 - cos*cy64))
		if d1 > height64/2 || d2 > width64/2 {
			continue
		}
		count++
	}
	return count
}

func getIntHeaders(headers map[string][]string, field string) ([]int, error) {
	vals := []int{}
	for _, v := range headers[field] {
		vi, err := strconv.Atoi(v)
		if err != nil {
			return nil, fmt.Errorf("invalid int field %s", field)
		}
		vals = append(vals, vi)
	}
	return vals, nil
}

func checkfield(fields map[string]int, sizes, counts []int, types []string, field string) error {
	i, ok := fields[field]
	if !ok {
		return ErrInvalidPcdFormat
	}
	if sizes[i] != 4 {
		return ErrUnsupportPcdFieldSize
	}
	if types[i] != "F" {
		return ErrUnsupportPcdFieldType
	}
	return nil
}

func getfieldIndexAndOffset(fields map[string]int, sizes, counts []int, field string) (idx, begin, end int) {
	idx = -1
	id, ok := fields[field]
	if !ok {
		return
	}
	idx = 0
	for i := 0; i < id; i++ {
		idx += counts[i]
		begin += sizes[i] * counts[i]
	}
	end = begin + sizes[id]*counts[id]
	return
}

func AsciiGetFloats(r *bufio.Reader, fs *[]float64) (err error) {
	line, _, err := r.ReadLine()
	if err != nil {
		return
	}
	var v float64
	for _, r := range strings.Split(string(line), " ") {
		v, err = strconv.ParseFloat(r, 64)
		if err != nil {
			return
		}
		*fs = append(*fs, v)
	}
	return
}
