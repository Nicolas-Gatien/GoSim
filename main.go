package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Vector2 struct {
	x, y float64
}

type Star struct {
	position Vector2
}

type Knight struct {
	position    Vector2
	nearestStar Star
	movingLeft  bool
	lifetime    float64
	moveSpeed   float64
	sightRange  float64
}

type Game struct {
	KNIGHT_IMAGE *ebiten.Image
	STAR_IMAGE   *ebiten.Image
	stars        []Star
	knights      []Knight
	timestamp    int
}

const GameWidth = 320
const GameHeight = 240

func Distance(pos1 Vector2, pos2 Vector2) float64 {
	distance := math.Sqrt(math.Pow((pos2.x-pos1.x), 2) + math.Pow((pos2.y-pos1.y), 2))

	return distance
}

func RandomPosition() Vector2 {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	return Vector2{
		x: random.Float64() * GameWidth,
		y: random.Float64() * GameHeight,
	}
}

func JitterPosition(position Vector2, intensity float64) Vector2 {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	position.x += (random.Float64() - random.Float64()) * intensity
	position.y += (random.Float64() - random.Float64()) * intensity

	return position
}

func (g *Game) Update() error {
	random := rand.New(rand.NewSource(time.Now().UnixNano()))
	g.timestamp += 1

	if math.Remainder(float64(g.timestamp), 6.0) == 0.0 {
		g.stars = append(g.stars, Star{position: RandomPosition()})
	}

	for i, star := range g.stars {
		g.stars[i].position = JitterPosition(star.position, 0.1)
	}

	knightKillIndices := make([]int, 0)
	for i, knight := range g.knights {
		g.knights[i].lifetime += 1 + (knight.moveSpeed * knight.moveSpeed) + math.Abs(knight.sightRange/90)

		if len(g.stars) == 0 {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		minDistance := Distance(g.stars[0].position, knight.position)
		closestStar := &g.stars[0]
		starIndex := 0

		for i, star := range g.stars {
			currentDistance := Distance(star.position, knight.position)
			if currentDistance < minDistance {
				closestStar = &star
				minDistance = currentDistance
				starIndex = i
			}
		}

		if knight.lifetime > 480 {
			knightKillIndices = append(knightKillIndices, i)
		}

		if knight.lifetime < 60 {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		if minDistance > knight.sightRange {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		if closestStar.position.x <= knight.position.x {
			g.knights[i].position.x -= knight.moveSpeed
			g.knights[i].movingLeft = true
		} else {
			g.knights[i].position.x += knight.moveSpeed
			g.knights[i].movingLeft = false
		}

		if closestStar.position.y <= knight.position.y {
			g.knights[i].position.y -= knight.moveSpeed
		} else {
			g.knights[i].position.y += knight.moveSpeed
		}

		if minDistance <= 4 {
			g.stars[starIndex] = g.stars[len(g.stars)-1]
			if len(g.stars) == 1 {
				g.stars = nil
			} else {
				g.stars = g.stars[:len(g.stars)-1]
			}

			g.knights[i].lifetime -= 90

			for i := 0; i < 1; i++ {
				g.knights = append(g.knights, Knight{
					position:   knight.position,
					moveSpeed:  knight.moveSpeed + random.Float64() - random.Float64(),
					sightRange: knight.sightRange + random.Float64() - random.Float64(),
					lifetime:   0,
				})
			}

		}

	}

	for i := 0; i < len(knightKillIndices); i++ {
		// knight kill index 38, 71, knights array size is 71.
		// 38 is removed, size becomes 70, and the second index is out of range
		g.knights[knightKillIndices[i]] = g.knights[len(g.knights)-1]
		g.knights[len(g.knights)-1] = Knight{}
		g.knights = g.knights[:len(g.knights)-1]
		for j := 0; j < len(knightKillIndices); j++ {
			knightKillIndices[j] -= 1
		}
	}

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, star := range g.stars {
		opts := ebiten.DrawImageOptions{}
		opts.GeoM.Translate(star.position.x-float64(g.STAR_IMAGE.Bounds().Dx()/2), star.position.y-float64(g.STAR_IMAGE.Bounds().Dy()/2))
		screen.DrawImage(g.STAR_IMAGE, &opts)
	}

	speedSum := 0.0
	sightSum := 0.0

	for _, knight := range g.knights {
		opts := ebiten.DrawImageOptions{}
		if knight.movingLeft == true {
			opts.GeoM.Scale(-1, 1)
			opts.GeoM.Translate(8, 0)
		}
		opts.GeoM.Translate(knight.position.x-4, knight.position.y-4)

		screen.DrawImage(g.KNIGHT_IMAGE, &opts)
		//ebitenutil.DebugPrintAt(screen, fmt.Sprint(math.Round(knight.lifetime)), int(knight.position.x), int(knight.position.y-16))
		speedSum += knight.moveSpeed
		sightSum += knight.sightRange
	}
	ebitenutil.DebugPrintAt(screen, "Speed "+fmt.Sprint(speedSum/float64(len(g.knights))), 5, 5)
	ebitenutil.DebugPrintAt(screen, "Sight "+fmt.Sprint(sightSum/float64(len(g.knights))), 5, 16)

}

func (g *Game) Layout(outsideWidth, outsideHeight int) (screenWidth, screenHeight int) {
	return GameWidth, GameHeight
}

func main() {
	ebiten.SetWindowSize(640, 480)
	ebiten.SetWindowTitle("Hellow, World!")
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)

	random := rand.New(rand.NewSource(time.Now().UnixNano()))

	knightImage, _, err := ebitenutil.NewImageFromFile("tinyKnight.png")
	if err != nil {
		log.Fatal(err)
	}

	starImage, _, err := ebitenutil.NewImageFromFile("coin.png")
	if err != nil {
		log.Fatal(err)
	}

	numOfStars := 100
	stars := make([]Star, numOfStars)
	for i := 0; i < numOfStars; i++ {
		stars[i] = Star{
			position: RandomPosition(),
		}
	}

	numOfKnights := 100
	knights := make([]Knight, numOfKnights)
	for i := 0; i < numOfKnights; i++ {
		knights[i] = Knight{
			position:   RandomPosition(),
			moveSpeed:  0.5 + random.Float64() - random.Float64(),
			sightRange: 30 + ((random.Float64() - random.Float64()) * 50),
		}
	}

	if err := ebiten.RunGame(&Game{KNIGHT_IMAGE: knightImage, STAR_IMAGE: starImage, stars: stars, knights: knights}); err != nil {
		log.Fatal(err)
	}
}
