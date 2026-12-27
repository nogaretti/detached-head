package game

import "image/color"

func hex(v uint32) color.RGBA {
	return color.RGBA{uint8(v >> 16), uint8(v >> 8), uint8(v), 0xff}
}

var (
	colBackground = hex(0x0e0f14)
	colFloor      = hex(0x2b2e3b)
	colWall       = hex(0x5c6178)
	colPlayer     = hex(0xf2c14e)
	colLabel      = hex(0x7f9cd8)
	colDirLabel   = hex(0xc58fdb)
	colOrig       = hex(0xc58fdb)
	colHUD        = hex(0x8a90a8)
	colHUDAccent  = hex(0xe8e9f0)

	colGlitch      = hex(0x4de1c1)
	colPortal      = hex(0x4de1c1)
	colPortalDim   = hex(0x2a7f6e)
	colReflogFloor = hex(0x2a2338)
	colReflogWall  = hex(0x4a3563)
	colEcho        = hex(0x6b5a85)
	colCorrupt     = hex(0x1f6b5e)

	colHP          = hex(0x8fd18f)
	colMonster     = hex(0xe5636f)
	colMonsterHurt = hex(0x9c4750)
	colOrigin      = hex(0xf5d76e)
	colStairs      = hex(0xf2a65a)
	colWarning     = hex(0xd8a657)
	colFileFloor   = hex(0x263040)
	colFileWall    = hex(0x34405a)
	colModified    = hex(0xe8c547)
	colChecked     = hex(0x55596b)
	colDisabled    = hex(0x6f7489)
)

type ebitenColor = color.RGBA

func scaleAlpha(c color.RGBA, a float32) color.RGBA {
	return color.RGBA{uint8(float32(c.R) * a), uint8(float32(c.G) * a), uint8(float32(c.B) * a), uint8(float32(c.A) * a)}
}
