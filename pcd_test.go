package pcd

import (
	"bytes"
	"math"
	"os"
	"testing"
)

func TestDecodePCD(t *testing.T) {
	var pcdf = "./test.pcd"
	pcdio, err := os.Open(pcdf)
	if err != nil {
		t.Fatalf("Failed to open PCD file: %v", err)
	}
	defer pcdio.Close()

	d, err := DecodePcd(pcdio)
	if err != nil {
		t.Fatalf("Failed to decode PCD: %v", err)
	}

	if d == nil {
		t.Fatal("Decoded PCD is nil")
	}

	if len(d.Points) == 0 {
		t.Fatal("Decoded PCD has no points")
	}

	t.Logf("Successfully decoded PCD with %d points", len(d.Points))

	if !d.IsValid() {
		t.Error("Decoded PCD is not valid")
	}

	min, max, avg, std := d.GetStatistics()
	t.Logf("Statistics - Min: X=%.2f Y=%.2f Z=%.2f", min.X, min.Y, min.Z)
	t.Logf("Statistics - Max: X=%.2f Y=%.2f Z=%.2f", max.X, max.Y, max.Z)
	t.Logf("Statistics - Avg: X=%.2f Y=%.2f Z=%.2f", avg.X, avg.Y, avg.Z)
	t.Logf("Statistics - Std: X=%.2f Y=%.2f Z=%.2f", std.X, std.Y, std.Z)
}

func TestEncodePCD(t *testing.T) {
	pcd := NewPcd()
	pcd.AddPoint(Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5})
	pcd.AddPoint(Point{X: 4.0, Y: 5.0, Z: 6.0, R: 0.8})
	pcd.AddPoint(Point{X: 7.0, Y: 8.0, Z: 9.0, R: 1.0})

	var buf bytes.Buffer
	err := pcd.Encode(&buf)
	if err != nil {
		t.Fatalf("Failed to encode PCD: %v", err)
	}

	if buf.Len() == 0 {
		t.Fatal("Encoded PCD is empty")
	}

	t.Logf("Successfully encoded PCD with %d bytes", buf.Len())

	decoded, err := DecodePcd(&buf)
	if err != nil {
		t.Fatalf("Failed to decode encoded PCD: %v", err)
	}

	if decoded.PointCount() != pcd.PointCount() {
		t.Errorf("Point count mismatch: got %d, want %d", decoded.PointCount(), pcd.PointCount())
	}

	for i := 0; i < pcd.PointCount(); i++ {
		if decoded.Points[i].X != pcd.Points[i].X ||
			decoded.Points[i].Y != pcd.Points[i].Y ||
			decoded.Points[i].Z != pcd.Points[i].Z {
			t.Errorf("Point %d mismatch: got (%.2f, %.2f, %.2f), want (%.2f, %.2f, %.2f)",
				i, decoded.Points[i].X, decoded.Points[i].Y, decoded.Points[i].Z,
				pcd.Points[i].X, pcd.Points[i].Y, pcd.Points[i].Z)
		}
	}
}

func TestDecodeEncodeRoundTrip(t *testing.T) {
	var pcdf = "./test.pcd"
	pcdio, err := os.Open(pcdf)
	if err != nil {
		t.Skipf("Skipping test: failed to open PCD file: %v", err)
	}
	defer pcdio.Close()

	original, err := DecodePcd(pcdio)
	if err != nil {
		t.Fatalf("Failed to decode PCD: %v", err)
	}

	var buf bytes.Buffer
	err = original.Encode(&buf)
	if err != nil {
		t.Fatalf("Failed to encode PCD: %v", err)
	}

	decoded, err := DecodePcd(&buf)
	if err != nil {
		t.Fatalf("Failed to decode encoded PCD: %v", err)
	}

	if decoded.PointCount() != original.PointCount() {
		t.Errorf("Point count mismatch after round trip: got %d, want %d",
			decoded.PointCount(), original.PointCount())
	}

	for i := 0; i < original.PointCount(); i++ {
		if math.Abs(float64(decoded.Points[i].X-original.Points[i].X)) > 0.001 ||
			math.Abs(float64(decoded.Points[i].Y-original.Points[i].Y)) > 0.001 ||
			math.Abs(float64(decoded.Points[i].Z-original.Points[i].Z)) > 0.001 {
			t.Errorf("Point %d mismatch after round trip", i)
		}
	}
}

func TestBinEncodeDecode(t *testing.T) {
	bin := NewBin()
	bin.AddPoint(Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5})
	bin.AddPoint(Point{X: 4.0, Y: 5.0, Z: 6.0, R: 0.8})
	bin.AddPoint(Point{X: 7.0, Y: 8.0, Z: 9.0, R: 1.0})

	var buf bytes.Buffer
	err := bin.Encode(&buf)
	if err != nil {
		t.Fatalf("Failed to encode Bin: %v", err)
	}

	expectedSize := bin.Count() * BinPointDataLen
	if buf.Len() != expectedSize {
		t.Errorf("Encoded size mismatch: got %d, want %d", buf.Len(), expectedSize)
	}

	decoded, err := DecodeBin(&buf)
	if err != nil {
		t.Fatalf("Failed to decode Bin: %v", err)
	}

	if decoded.Count() != bin.Count() {
		t.Errorf("Point count mismatch: got %d, want %d", decoded.Count(), bin.Count())
	}

	for i := 0; i < bin.Count(); i++ {
		if decoded.Points[i].X != bin.Points[i].X ||
			decoded.Points[i].Y != bin.Points[i].Y ||
			decoded.Points[i].Z != bin.Points[i].Z ||
			decoded.Points[i].R != bin.Points[i].R {
			t.Errorf("Point %d mismatch", i)
		}
	}
}

func TestBinToPcd(t *testing.T) {
	bin := NewBin()
	bin.AddPoint(Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5})
	bin.AddPoint(Point{X: 4.0, Y: 5.0, Z: 6.0, R: 0.8})

	pcd, err := bin.ToPcd()
	if err != nil {
		t.Fatalf("Failed to convert Bin to PCD: %v", err)
	}

	if pcd.Count() != bin.Count() {
		t.Errorf("Point count mismatch: got %d, want %d", pcd.Count(), bin.Count())
	}

	for i := 0; i < bin.Count(); i++ {
		if pcd.Points[i].X != bin.Points[i].X ||
			pcd.Points[i].Y != bin.Points[i].Y ||
			pcd.Points[i].Z != bin.Points[i].Z {
			t.Errorf("Point %d mismatch after conversion", i)
		}
	}
}

func TestPointCloudOperations(t *testing.T) {
	pcd := NewPcd()
	pcd.AddPoint(Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5})
	pcd.AddPoint(Point{X: 4.0, Y: 5.0, Z: 6.0, R: 0.8})
	pcd.AddPoint(Point{X: 7.0, Y: 8.0, Z: 9.0, R: 1.0})

	t.Run("Clone", func(t *testing.T) {
		cloned := pcd.Clone()
		if cloned.PointCount() != pcd.PointCount() {
			t.Errorf("Clone failed: got %d points, want %d", cloned.PointCount(), pcd.PointCount())
		}
	})

	t.Run("GetCentroid", func(t *testing.T) {
		centroid := pcd.GetCentroid()
		expectedX := float32((1.0 + 4.0 + 7.0) / 3.0)
		expectedY := float32((2.0 + 5.0 + 8.0) / 3.0)
		expectedZ := float32((3.0 + 6.0 + 9.0) / 3.0)

		if math.Abs(float64(centroid.X-expectedX)) > 0.001 ||
			math.Abs(float64(centroid.Y-expectedY)) > 0.001 ||
			math.Abs(float64(centroid.Z-expectedZ)) > 0.001 {
			t.Errorf("Centroid mismatch: got (%.2f, %.2f, %.2f), want (%.2f, %.2f, %.2f)",
				centroid.X, centroid.Y, centroid.Z, expectedX, expectedY, expectedZ)
		}
	})

	t.Run("Translate", func(t *testing.T) {
		translated := pcd.Translate(1.0, 2.0, 3.0)
		if translated.PointCount() != pcd.PointCount() {
			t.Errorf("Translate failed: point count mismatch")
		}

		expectedX := pcd.Points[0].X + 1.0
		expectedY := pcd.Points[0].Y + 2.0
		expectedZ := pcd.Points[0].Z + 3.0

		if translated.Points[0].X != expectedX ||
			translated.Points[0].Y != expectedY ||
			translated.Points[0].Z != expectedZ {
			t.Error("Translate failed: point values mismatch")
		}
	})

	t.Run("FilterByBounds", func(t *testing.T) {
		filtered := pcd.FilterByBounds(0, 5, 0, 6, 0, 7)
		if filtered.PointCount() != 2 {
			t.Errorf("FilterByBounds failed: got %d points, want 2", filtered.PointCount())
		}
	})

	t.Run("Downsample", func(t *testing.T) {
		downsampled := pcd.Downsample(2)
		if downsampled.PointCount() != 2 {
			t.Errorf("Downsample failed: got %d points, want 2", downsampled.PointCount())
		}
	})
}

func TestPointOperations(t *testing.T) {
	p1 := Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5}
	p2 := Point{X: 4.0, Y: 6.0, Z: 8.0, R: 0.8}

	t.Run("DistanceTo", func(t *testing.T) {
		distance := p1.DistanceTo(p2)
		expected := float32(math.Sqrt(50))
		if math.Abs(float64(distance-expected)) > 0.001 {
			t.Errorf("DistanceTo failed: got %.2f, want %.2f", distance, expected)
		}
	})

	t.Run("Add", func(t *testing.T) {
		sum := p1.Add(p2)
		if sum.X != 5.0 || sum.Y != 8.0 || sum.Z != 11.0 {
			t.Error("Add failed")
		}
	})

	t.Run("Subtract", func(t *testing.T) {
		diff := p2.Subtract(p1)
		if diff.X != 3.0 || diff.Y != 4.0 || diff.Z != 5.0 {
			t.Error("Subtract failed")
		}
	})

	t.Run("Scale", func(t *testing.T) {
		scaled := p1.Scale(2.0)
		if scaled.X != 2.0 || scaled.Y != 4.0 || scaled.Z != 6.0 {
			t.Error("Scale failed")
		}
	})
}

func TestTransformations(t *testing.T) {
	pcd := NewPcd()
	pcd.AddPoint(Point{X: 1.0, Y: 0.0, Z: 0.0, R: 1.0})
	pcd.AddPoint(Point{X: 0.0, Y: 1.0, Z: 0.0, R: 1.0})

	t.Run("RotateZ", func(t *testing.T) {
		rotated := pcd.RotateZ(math.Pi / 2)
		if math.Abs(float64(rotated.Points[0].X)) > 0.001 ||
			math.Abs(float64(rotated.Points[0].Y-1.0)) > 0.001 {
			t.Error("RotateZ failed")
		}
	})

	t.Run("Scale", func(t *testing.T) {
		scaled := pcd.Scale(2.0, 2.0, 2.0)
		if scaled.Points[0].X != 2.0 || scaled.Points[1].Y != 2.0 {
			t.Error("Scale failed")
		}
	})
}

func TestMerge(t *testing.T) {
	pcd1 := NewPcd()
	pcd1.AddPoint(Point{X: 1.0, Y: 2.0, Z: 3.0, R: 0.5})

	pcd2 := NewPcd()
	pcd2.AddPoint(Point{X: 4.0, Y: 5.0, Z: 6.0, R: 0.8})

	merged := pcd1.Merge(pcd2)
	if merged.PointCount() != 2 {
		t.Errorf("Merge failed: got %d points, want 2", merged.PointCount())
	}
}

func TestErrorHandling(t *testing.T) {
	t.Run("DecodeInvalidPCD", func(t *testing.T) {
		invalidData := []byte("invalid pcd data")
		_, err := DecodePcd(bytes.NewReader(invalidData))
		if err == nil {
			t.Error("Expected error when decoding invalid PCD, got nil")
		}
	})

	t.Run("DecodeInvalidBin", func(t *testing.T) {
		invalidData := []byte("invalid")
		_, err := DecodeBin(bytes.NewReader(invalidData))
		if err == nil {
			t.Error("Expected error when decoding invalid Bin, got nil")
		}
	})

	t.Run("EncodeNilPCD", func(t *testing.T) {
		var pcd *Pcd
		var buf bytes.Buffer
		err := pcd.Encode(&buf)
		if err == nil {
			t.Error("Expected error when encoding nil PCD, got nil")
		}
	})

	t.Run("EncodeNilBin", func(t *testing.T) {
		var bin *Bin
		var buf bytes.Buffer
		err := bin.Encode(&buf)
		if err == nil {
			t.Error("Expected error when encoding nil Bin, got nil")
		}
	})
}

func TestHelperFunctions(t *testing.T) {
	t.Run("ByteSliceAsFloat32Slice", func(t *testing.T) {
		data := []byte{0x00, 0x00, 0x80, 0x3F, 0x00, 0x00, 0x00, 0x40}
		floats := ByteSliceAsFloat32Slice(data)
		if len(floats) != 2 {
			t.Errorf("Expected 2 floats, got %d", len(floats))
		}
		if math.Abs(float64(floats[0]-1.0)) > 0.001 {
			t.Errorf("Expected 1.0, got %.2f", floats[0])
		}
	})

	t.Run("Float32SliceAsByteSlice", func(t *testing.T) {
		floats := []float32{1.0, 2.0}
		data := Float32SliceAsByteSlice(floats)
		if len(data) != 8 {
			t.Errorf("Expected 8 bytes, got %d", len(data))
		}
	})

	t.Run("CreateIdentityMatrix", func(t *testing.T) {
		matrix := CreateIdentityMatrix()
		if matrix[0][0] != 1.0 || matrix[1][1] != 1.0 || matrix[2][2] != 1.0 || matrix[3][3] != 1.0 {
			t.Error("CreateIdentityMatrix failed")
		}
	})

	t.Run("CreateTranslationMatrix", func(t *testing.T) {
		matrix := CreateTranslationMatrix(1.0, 2.0, 3.0)
		if matrix[0][3] != 1.0 || matrix[1][3] != 2.0 || matrix[2][3] != 3.0 {
			t.Error("CreateTranslationMatrix failed")
		}
	})
}

func NewPcd() *Pcd {
	return &Pcd{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}
}

func NewBin() *Bin {
	return &Bin{
		PointCloud: PointCloud{
			Points: make([]Point, 0),
		},
	}
}
