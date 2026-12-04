package main

import (
	"fmt"
	"math"
	"regexp"
	"strconv"
	"strings"
)

// Coordinate 3次元座標
type Coordinate struct {
	X, Y, Z float64
}

// MachineState マシニングセンタの現在状態
type MachineState struct {
	Pos      Coordinate
	FeedRate float64
	Mode     string // G00, G01
	ToolRad  float64
}

// Workpiece ワーク（ボクセル配列による切削表現: true=材料あり, false=切削済み）
type Workpiece struct {
	Width, Depth, Height int
	Voxels               [][][]bool
}

func NewWorkpiece(w, d, h int) *Workpiece {
	v := make([][][]bool, w)
	for x := 0; x < w; x++ {
		v[x] = make([][]bool, d)
		for y := 0; y < d; y++ {
			v[x][y] = make([]bool, h)
			for z := 0; z < h; z++ {
				v[x][y][z] = true // 初期状態はすべて材料あり
			}
		}
	}
	return &Workpiece{Width: w, Depth: d, Height: h, Voxels: v}
}

// Cut 工具位置に基づいてボクセルを削り取る
func (wp *Workpiece) Cut(pos Coordinate, radius float64) {
	// Z=0をワーク上面とし、マイナス方向へ削る想定
	zLimit := int(math.Round(float64(wp.Height) + pos.Z))
	if zLimit >= wp.Height {
		return // ワークより上に工具がある
	}
	if zLimit < 0 {
		zLimit = 0
	}

	minX := int(math.Max(0, math.Floor(pos.X-radius)))
	maxX := int(math.Min(float64(wp.Width-1), math.Ceil(pos.X+radius)))
	minY := int(math.Max(0, math.Floor(pos.Y-radius)))
	maxY := int(math.Min(float64(wp.Depth-1), math.Ceil(pos.Y+radius)))

	for x := minX; x <= maxX; x++ {
		for y := minY; y <= maxY; y++ {
			dx := float64(x) - pos.X
			dy := float64(y) - pos.Y
			if dx*dx+dy*dy <= radius*radius {
				for z := zLimit; z < wp.Height; z++ {
					wp.Voxels[x][y][z] = false // 切削実行
				}
			}
		}
	}
}

// InterpolateAndCut 線形補間しながら工具を移動させ切削
func (m *MachineState) MoveTo(target Coordinate, wp *Workpiece) {
	dist := math.Sqrt(
		math.Pow(target.X-m.Pos.X, 2) +
			math.Pow(target.Y-m.Pos.Y, 2) +
			math.Pow(target.Z-m.Pos.Z, 2),
	)
	steps := int(math.Ceil(dist * 2)) // 0.5mm刻みで補間
	if steps == 0 {
		steps = 1
	}

	for i := 1; i <= steps; i++ {
		t := float64(i) / float64(steps)
		curr := Coordinate{
			X: m.Pos.X + (target.X-m.Pos.X)*t,
			Y: m.Pos.Y + (target.Y-m.Pos.Y)*t,
			Z: m.Pos.Z + (target.Z-m.Pos.Z)*t,
		}
		wp.Cut(curr, m.ToolRad)
	}
	m.Pos = target
}

func main() {
	// 40x40x10mmのワーク、半径3mm(φ6)エンドミル
	wp := NewWorkpiece(40, 40, 10)
	cnc := MachineState{
		Pos:     Coordinate{0, 0, 10},
		ToolRad: 3.0,
	}

	gcode := `
G00 X10 Y10 Z5
G01 Z-3 F200
G01 X30 Y10 F500
G01 X30 Y30
G01 X10 Y30
G01 X10 Y10
G00 Z10
`
	re := regexp.MustCompile(`([GXYZF])([-.\d]+)`)
	for _, line := range strings.Split(gcode, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		target := cnc.Pos
		matches := re.FindAllStringSubmatch(line, -1)
		for _, m := range matches {
			val, _ := strconv.ParseFloat(m[2], 64)
			switch m[1] {
			case "G":
				cnc.Mode = fmt.Sprintf("G%02.0f", val)
			case "X":
				target.X = val
			case "Y":
				target.Y = val
			case "Z":
				target.Z = val
			case "F":
				cnc.FeedRate = val
			}
		}
		cnc.MoveTo(target, wp)
		fmt.Printf("[%s] Moved to X:%.1f Y:%.1f Z:%.1f\n", cnc.Mode, cnc.Pos.X, cnc.Pos.Y, cnc.Pos.Z)
	}

	// 上面(Z=9)の切削結果断面をASCIIアートで表示
	fmt.Println("\n--- Top View Cutting Result (# = Material, . = Cut) ---")
	for y := wp.Depth - 1; y >= 0; y-- {
		for x := 0; x < wp.Width; x++ {
			if wp.Voxels[x][y][9] {
				fmt.Print("#")
			} else {
				fmt.Print(".")
			}
		}
		fmt.Println()
	}
}
