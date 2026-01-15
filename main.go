package main

import (
	"math/rand"

	rl "github.com/gen2brain/raylib-go/raylib"
)

const (
	W = 900 
	H = 600
)

func rand_color(colors []rl.Color) rl.Color {
	return colors[rand.Intn(4)]
}

func main() {
	rl.InitWindow(W, H, "DVD Logo")
	rl.SetTargetFPS(60)

	defer rl.CloseWindow()

	var LogoArr LogoArray
	colors := []rl.Color{rl.Blue, rl.Red, rl.Green, rl.Yellow}	

	for i := 0; i <= 10; i++ {
		LogoArr = append(LogoArr, Logo{
			x: int32(rand.Intn(800)),
			y: int32(rand.Intn(500)),
			vx: int32(rand.Intn(30) + 1),
			vy: int32(rand.Intn(10) + 1),
			radius: 40.0,
			color: rand_color(colors),
		})
	}

	for !rl.WindowShouldClose() {
		rl.BeginDrawing()
		rl.ClearBackground(rl.RayWhite)


		for i := range LogoArr {
			LogoArr[i].UpdateLogo()
			LogoArr[i].PrintLogo()
		}

		rl.EndDrawing()
	}
}

type LogoArray []Logo;

type Logo struct {
	x, y, vx, vy int32
	radius float32
	color rl.Color 
}

func (logo *Logo) PrintLogo() {
	rl.DrawCircle(logo.x, logo.y, logo.radius, logo.color)
}

func (logo *Logo) UpdateLogo() {

	r := int32(logo.radius)
	
	logo.x += logo.vx 
	logo.y += logo.vy

	if logo.x - r < 0 {
		logo.vx = -logo.vx 
	} 
	if logo.x + r > W {
		logo.vx = -logo.vx 
	} 
	if logo.y - r < 0 {
		logo.vy = -logo.vy 
	} 
	if logo.y + r > H {
		logo.vy = -logo.vy 
	} 
}
