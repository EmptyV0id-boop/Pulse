// Generate the Windows resources and dashboard icon together.
package main

import (
	"fmt"
	"github.com/tc-hib/winres"
	"github.com/tc-hib/winres/version"
	"image"
	"image/color"
	"image/png"
	"math"
	"os"
	"strings"
)

func check(err error) {
	if err != nil {
		panic(err)
	}
}

// Render the waveform at each display scale with rounded joins and caps.
func icon(n int, rounded bool) image.Image {
	points := [][2]float64{{14, 53}, {30, 53}, {41, 23}, {56, 78}, {68, 39}, {75, 53}, {86, 53}}
	img := image.NewNRGBA(image.Rect(0, 0, n, n))
	width := math.Max(4.2, 75/float64(n))
	for y := 0; y < n; y++ {
		for x := 0; x < n; x++ {
			var r, g, b, a int
			for i := 0; i < 4; i++ {
				for j := 0; j < 4; j++ {
					u, v := (float64(x)+(float64(i)+.5)/4)*100/float64(n), (float64(y)+(float64(j)+.5)/4)*100/float64(n)
					if rounded && math.Hypot(math.Max(math.Abs(u-50)-25, 0), math.Max(math.Abs(v-50)-25, 0)) > 23 {
						continue
					}
					a++
					t := (u + v) / 200
					cr, cg, cb := int(180-123*t), int(115-92*t), int(255-56*t)
					for k, p := range points[1:] {
						q := points[k]
						dx, dy := p[0]-q[0], p[1]-q[1]
						f := math.Max(0, math.Min(1, ((u-q[0])*dx+(v-q[1])*dy)/(dx*dx+dy*dy)))
						if math.Hypot(u-q[0]-f*dx, v-q[1]-f*dy) <= width {
							cr, cg, cb = 255, 255, 255
							break
						}
					}
					r += cr
					g += cg
					b += cb
				}
			}
			if a > 0 {
				img.SetNRGBA(x, y, color.NRGBA{uint8(r / a), uint8(g / a), uint8(b / a), uint8(a * 255 / 16)})
			}
		}
	}
	return img
}

func main() {
	data, err := os.ReadFile("VERSION")
	check(err)
	tag := strings.TrimSpace(string(data))
	var v [4]uint16
	_, err = fmt.Sscanf(tag, "%d.%d.%d", &v[0], &v[1], &v[2])
	check(err)
	info := version.Info{FileVersion: v, ProductVersion: v}
	for k, s := range map[string]string{version.FileDescription: "Pulse", version.ProductName: "Pulse", version.InternalName: "Pulse", version.OriginalFilename: "Pulse.exe", version.FileVersion: tag, version.ProductVersion: tag} {
		check(info.Set(version.LangDefault, k, s))
	}
	var rs winres.ResourceSet
	rs.SetVersionInfo(info)
	// Home Screen launchers mask the square themselves. Transparent padding
	// would expose the launcher background around the gradient.
	for _, size := range []int{180, 512} {
		f, err := os.Create(fmt.Sprintf("mobile-%d.png", size))
		check(err)
		check(png.Encode(f, icon(size, false)))
		check(f.Close())
	}
	var images []image.Image
	for _, n := range []int{256, 128, 96, 64, 48, 40, 32, 24, 20, 16} {
		im := icon(n, true)
		images = append(images, im)
		if n == 96 {
			f, e := os.Create("brand.png")
			check(e)
			check(png.Encode(f, im))
			check(f.Close())
		}
	}
	ico, err := winres.NewIconFromImages(images)
	check(err)
	file, err := os.Create("Pulse.ico")
	check(err)
	check(ico.SaveICO(file))
	check(file.Close())
	check(rs.SetIcon(winres.ID(1), ico))
	f, err := os.Create("brand_windows_amd64.syso")
	check(err)
	check(rs.WriteObject(f, winres.ArchAMD64))
	check(f.Close())
}
