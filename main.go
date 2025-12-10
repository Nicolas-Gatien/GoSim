package main

import (
	"fmt"
	"image/color"
	"log"
	"math"
	"math/rand"
	"slices"
	"sort"
	"time"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/ebitenutil"
)

type Vector2 struct {
	x, y float64
}

type Coin struct {
	position Vector2
}

type Slime struct {
	position Vector2
	lifetime float64
}

type Knight struct {
	position    Vector2
	nearestCoin Coin
	movingLeft  bool
	lifetime    float64
	moveSpeed   float64
	sightRange  float64
}

type Game struct {
	KNIGHT_IMAGE *ebiten.Image
	COIN_IMAGE   *ebiten.Image
	SLIME_IMAGE  *ebiten.Image
	coins        []Vector2
	knights      []Knight
	slimes       []Slime
	timestamp    int
}

const GameWidth = 320
const GameHeight = 240

type Node struct {
	position Vector2
	side1    []Vector2
	side2    []Vector2
	node1    *Node
	node2    *Node
}

func SplitSection(points []Vector2, axis string) Node {
	switch axis {
	case "x":
		sort.Slice(points, func(i, j int) bool {
			return points[i].x < points[j].x
		})
	case "y":
		sort.Slice(points, func(i, j int) bool {
			return points[i].y < points[j].y
		})
	default:
		log.Fatal(axis)
	}

	middle := points[(len(points)-1)/2]
	side1 := []Vector2{}
	side2 := []Vector2{}

	for _, point := range points {
		switch axis {
		case "x":
			if point.x < middle.x {
				side1 = append(side1, point)
			}
			if point.x > middle.x {
				side2 = append(side2, point)
			}
		case "y":
			if point.y < middle.y {
				side1 = append(side1, point)
			}
			if point.y > middle.y {
				side2 = append(side2, point)
			}
		default:
			log.Fatal(axis)
		}
	}

	return Node{
		position: middle,
		side1:    side1,
		side2:    side2,
	}
}

func CreateChildren(root Node, axis string) Node {
	newAxis := "y"
	if axis == "y" {
		newAxis = "x"
	}

	if len(root.side1) > 0 {
		node1 := SplitSection(root.side1, axis)
		node1 = CreateChildren(node1, newAxis)
		root.node1 = &node1
	}
	if len(root.side2) > 0 {
		node2 := SplitSection(root.side2, axis)
		node2 = CreateChildren(node2, newAxis)
		root.node2 = &node2
	}
	return root
}

func BuildTree(points []Vector2) Node {
	sort.Slice(points, func(i, j int) bool {
		return points[i].x < points[j].x
	})

	root := SplitSection(points, "x")
	root = CreateChildren(root, "y")

	return root
}

func FindNearestPosition(target Vector2, tree Node) Vector2 {
	distance1 := Distance(target, tree.node1.position)
	distance2 := Distance(target, tree.node2.position)

	if distance1 < distance2 {
		if tree.node1.node1 != nil {
			return FindNearestPosition(target, *tree.node1)
		}
		return tree.node1.position
	} else {
		if tree.node2.node1 != nil {
			return FindNearestPosition(target, *tree.node2)
		}
		return tree.node2.position
	}
}

func RemoveDuplicate[T comparable](sliceList []T) []T {
	allKeys := make(map[T]bool)
	list := []T{}
	for _, item := range sliceList {
		if _, value := allKeys[item]; !value {
			allKeys[item] = true
			list = append(list, item)
		}
	}
	return list
}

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
	//random := rand.New(rand.NewSource(time.Now().UnixNano()))
	g.timestamp += 1

	coinTree := BuildTree(g.coins)

	if math.Remainder(float64(g.timestamp), 1.0) == 0.0 {
		g.coins = append(g.coins, RandomPosition())
	}

	for i, coin := range g.coins {
		g.coins[i] = JitterPosition(coin, 0.1)
	}

	knightKillIndices := make([]int, 0)
	for i, knight := range g.knights {
		g.knights[i].lifetime += 1 + (knight.moveSpeed * knight.moveSpeed) + math.Abs(knight.sightRange/90)

		if len(g.coins) == 0 {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		targetPosition := FindNearestPosition(knight.position, coinTree)
		fmt.Println(Distance(targetPosition, knight.position))
		if knight.lifetime > 480 {
			knightKillIndices = append(knightKillIndices, i)
		}

		if knight.lifetime < 60 {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		if Distance(knight.position, targetPosition) > knight.sightRange {
			g.knights[i].position = JitterPosition(knight.position, knight.moveSpeed)
			continue
		}

		if targetPosition.x <= knight.position.x {
			g.knights[i].position.x -= knight.moveSpeed
			g.knights[i].movingLeft = true
		} else {
			g.knights[i].position.x += knight.moveSpeed
			g.knights[i].movingLeft = false
		}

		if targetPosition.y <= knight.position.y {
			g.knights[i].position.y -= knight.moveSpeed
		} else {
			g.knights[i].position.y += knight.moveSpeed
		}

		/*if minDistance <= 4 {
			g.coins[starIndex] = g.coins[len(g.coins)-1]
			if len(g.coins) == 1 {
				g.coins = nil
			} else {
				g.coins = g.coins[:len(g.coins)-1]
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

		}*/

	}

	/*slimeKillIndices := make([]int, 0)
	for i, slime := range g.slimes {
		g.slimes[i].lifetime += 1

		if len(g.knights) == 0 {
			g.slimes[i].position = JitterPosition(slime.position, 1)
			continue
		}

		minDistance := Distance(g.knights[0].position, slime.position)
		knightIndex := 0

		for i, knight := range g.knights {
			currentDistance := Distance(knight.position, slime.position)
			if currentDistance < minDistance {
				minDistance = currentDistance
				knightIndex = i
			}
		}

		if g.knights[knightIndex].position.x <= slime.position.x {
			g.slimes[i].position.x -= 0.2
		} else {
			g.slimes[i].position.x += 0.2
		}

		if g.knights[knightIndex].position.y <= slime.position.y {
			g.slimes[i].position.y -= 0.2
		} else {
			g.slimes[i].position.y += 0.2
		}

		if minDistance < 3 {
			g.slimes = append(g.slimes, Slime{position: slime.position})
			knightKillIndices = append(knightKillIndices, knightIndex)
		}

	}*/
	knightKillIndices = RemoveDuplicate(knightKillIndices)
	slices.Sort(knightKillIndices)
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
	/*
		for i := 0; i < len(slimeKillIndices); i++ {
			// knight kill index 38, 71, knights array size is 71.
			// 38 is removed, size becomes 70, and the second index is out of range
			g.slimes[slimeKillIndices[i]] = g.slimes[len(g.slimes)-1]
			g.slimes[len(g.slimes)-1] = Slime{}
			g.slimes = g.slimes[:len(g.slimes)-1]
			for j := 0; j < len(slimeKillIndices); j++ {
				slimeKillIndices[j] -= 1
			}
		}*/

	return nil
}

func (g *Game) Draw(screen *ebiten.Image) {
	screen.Fill(color.White)
	for _, coin := range g.coins {
		opts := ebiten.DrawImageOptions{}
		opts.GeoM.Translate(coin.x-float64(g.COIN_IMAGE.Bounds().Dx()/2), coin.y-float64(g.COIN_IMAGE.Bounds().Dy()/2))
		screen.DrawImage(g.COIN_IMAGE, &opts)
	}

	speedSum := 0.0
	sightSum := 0.0

	for _, knight := range g.knights {
		opts := ebiten.DrawImageOptions{}
		if knight.movingLeft {
			opts.GeoM.Scale(-1, 1)
			opts.GeoM.Translate(8, 0)
		}
		opts.GeoM.Translate(knight.position.x-4, knight.position.y-4)

		screen.DrawImage(g.KNIGHT_IMAGE, &opts)
		//ebitenutil.DebugPrintAt(screen, fmt.Sprint(math.Round(knight.lifetime)), int(knight.position.x), int(knight.position.y-16))
		speedSum += knight.moveSpeed
		sightSum += knight.sightRange
	}

	for _, slime := range g.slimes {
		opts := ebiten.DrawImageOptions{}
		opts.GeoM.Translate(slime.position.x-float64(g.SLIME_IMAGE.Bounds().Dx()/2), slime.position.y-float64(g.SLIME_IMAGE.Bounds().Dy()/2))
		screen.DrawImage(g.SLIME_IMAGE, &opts)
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

	coinImage, _, err := ebitenutil.NewImageFromFile("coin.png")
	if err != nil {
		log.Fatal(err)
	}

	slimeImage, _, err := ebitenutil.NewImageFromFile("slime.png")
	if err != nil {
		log.Fatal(err)
	}

	startingCoins := 100
	coins := make([]Vector2, startingCoins)
	for i := 0; i < startingCoins; i++ {
		coins[i] = RandomPosition()
	}

	startingKnights := 100
	knights := make([]Knight, startingKnights)
	for i := 0; i < startingKnights; i++ {
		knights[i] = Knight{
			position:   RandomPosition(),
			moveSpeed:  0.5 + random.Float64() - random.Float64(),
			sightRange: 30 + ((random.Float64() - random.Float64()) * 50),
		}
	}

	startingSlimes := 10
	slimes := make([]Slime, startingSlimes)
	for i := 0; i < startingSlimes; i++ {
		slimes[i] = Slime{
			position: RandomPosition(),
		}
	}

	if err := ebiten.RunGame(&Game{
		KNIGHT_IMAGE: knightImage,
		COIN_IMAGE:   coinImage,
		SLIME_IMAGE:  slimeImage,
		coins:        coins,
		knights:      knights,
		slimes:       slimes,
	}); err != nil {
		log.Fatal(err)
	}
}
