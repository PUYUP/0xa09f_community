package httpapi

import (
	"fmt"
	"math/rand/v2"
)

// randomHandle is a new member's starting handle, e.g. "user_k7q3m9x2".
// Random on purpose: a handle is public, and one made from the email would
// tell everyone the address ("hellopuyup" -> hellopuyup@gmail.com).
func randomHandle() string {
	b := make([]byte, 8)
	for i := range b {
		b[i] = slugAlphabet[rand.IntN(len(slugAlphabet))]
	}
	return "user_" + string(b)
}

// Names for a new member's first workshop: a star, planet or constellation
// and a number, e.g. "Jupiter 293 Workshops". Nothing personal in it; the
// owner renames it in Settings whenever they like.
var workshopNameWords = []string{
	"Andromeda", "Antares", "Aquila", "Arcturus", "Atlas", "Aurora", "Betelgeuse", "Callisto",
	"Capella", "Cassiopeia", "Ceres", "Comet", "Cygnus", "Deneb", "Draco", "Europa",
	"Ganymede", "Halley", "Hydra", "Io", "Jupiter", "Kepler", "Lyra", "Mars",
	"Mercury", "Neptune", "Nova", "Orion", "Pegasus", "Perseus", "Phoenix", "Pluto",
	"Polaris", "Pulsar", "Quasar", "Rigel", "Saturn", "Sirius", "Titan", "Triton",
	"Uranus", "Vega", "Venus", "Zenith",
}

func randomWorkshopName() string {
	return fmt.Sprintf("%s %d Workshops", workshopNameWords[rand.IntN(len(workshopNameWords))], 100+rand.IntN(900))
}
