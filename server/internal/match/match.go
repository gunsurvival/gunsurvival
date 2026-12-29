// Package match plays the game in a netcode room: it translates between the game's own
// types and what travels. Nothing else on the server knows the wire format.
package match

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"time"

	"google.golang.org/protobuf/proto"

	"github.com/gunsurvival/gunsurvival/netcode"
	pb "github.com/gunsurvival/gunsurvival/server/gen/gunsurvival/v1"
	"github.com/gunsurvival/gunsurvival/server/internal/banter"
	"github.com/gunsurvival/gunsurvival/server/internal/game"
	"github.com/gunsurvival/gunsurvival/server/internal/pull"
)

// patience is how long a player may be without a connection.
const patience = 30 * time.Second

type match struct {
	host  netcode.Host
	world *game.World
	desk  *pull.Desk
	// lawCost is what a law costs, in points.
	lawCost, points int
	places          int // 0 is no limit
	// enact puts the next law in force, in so many ticks.
	enact   func()
	enactIn int
	// requests are those that each law came from.
	requests map[uint32]*pull.Request
	numbers  []float64 // of the tuning without any law
	crew     crew
	tick     int
	voices   map[game.PlayerID]voice
	parlor   parlor
	rng      *rand.Rand // for what is no part of the world
}

// Config is what a room is like.
type Config struct {
	Seed uint32
	// Maintainer writes the laws that players ask for. nil if nobody does.
	Maintainer pull.Maintainer
	// LawCost is what they pay for one, in points.
	LawCost int
	// Points are what everybody begins with. To try laws out: they cost real money.
	Points int
	// Players is how many fit in, with those who only watch. 0 is no limit.
	Players int
	// Bots play as long as fewer than this many players do.
	Bots int
	// Talker answers for the bots. nil if they say nothing.
	Talker banter.Talker
	// Memory is what they know from before. nil for a new one.
	Memory *banter.Memory
}

var errFull = errors.New("the match is full")

// NewRoom makes a room with a new world, and tells whether it is full.
func NewRoom(c *Config) (r *netcode.Room, isFull func() bool) {
	world := game.NewWorld(c.Seed)
	var m *match
	r = netcode.NewRealtimeRoom(realtime(world.Map.Size), func(host netcode.Host) netcode.Simulation {
		m = newMatch(host, world, c)
		return m
	})
	return r, func() (full bool) {
		r.Do(func() { full = m.isFull() })
		return full
	}
}

func newMatch(host netcode.Host, world *game.World, c *Config) *match {
	m := &match{host: host, world: world, lawCost: c.LawCost, points: c.Points, places: c.Players, requests: map[uint32]*pull.Request{}, numbers: world.Book().Numbers(), crew: crew{size: c.Bots}, voices: map[game.PlayerID]voice{}, parlor: parlor{talker: c.Talker, memory: c.Memory, vows: map[vow]string{}}, rng: rand.New(rand.NewPCG(uint64(c.Seed), 3))} //nolint:gosec // nothing secret comes from it
	if m.parlor.memory == nil {
		m.parlor.memory, _ = banter.OpenMemory("") // which cannot fail
	}
	if c.Maintainer != nil {
		world.WishPrice = c.LawCost
	}
	m.desk = pull.NewDesk(c.Maintainer, m, host.Do)
	return m
}

func (m *match) Join(p netcode.PlayerID) ([]byte, error) {
	if m.isFull() {
		return nil, errFull
	}
	m.world.Join(game.PlayerID(p))
	m.world.Pay(game.PlayerID(p), m.points)
	return m.welcome(p)
}

func (m *match) isFull() bool {
	connected, _ := m.people()
	return m.places > 0 && connected >= m.places
}

// people counts those who are no bots. Some only watch.
func (m *match) people() (connected, playing int) {
	for _, s := range m.world.Seats() {
		if s.Bot {
			continue
		}
		connected++
		if s.Name != "" {
			playing++
		}
	}
	return connected, playing
}

func (m *match) Leave(p netcode.PlayerID) {
	m.forget(game.PlayerID(p))
	m.world.Leave(game.PlayerID(p))
}

// match is a [netcode.Returner]: a reload or a tunnel does not cost anybody their guns.

func (*match) Patience() time.Duration { return patience }

func (m *match) Away(p netcode.PlayerID) { m.world.Away(game.PlayerID(p)) }

func (m *match) Return(p netcode.PlayerID) ([]byte, error) {
	m.world.Return(game.PlayerID(p))
	return m.welcome(p)
}

func (m *match) welcome(p netcode.PlayerID) ([]byte, error) {
	welcome := &pb.Welcome{MapSeed: m.world.Seed, Tuning: m.numbers, Rulebook: m.rulebook(), Words: wordsOf(m.world.Words()), Plays: m.world.NameOf(game.PlayerID(p)) != ""}
	if m.desk.Staffed() {
		welcome.LawCost = uint32(m.lawCost) //nolint:gosec // small
	}
	data, err := proto.Marshal(&pb.ServerMessage{Payload: &pb.ServerMessage_Welcome{Welcome: welcome}})
	if err != nil {
		return nil, fmt.Errorf("encode welcome: %w", err)
	}
	return data, nil
}

// Receive ignores what it does not understand.
func (m *match) Receive(p netcode.PlayerID, data []byte) {
	var message pb.ClientMessage
	if err := proto.Unmarshal(data, &message); err != nil {
		return
	}
	id := game.PlayerID(p)
	switch payload := message.GetPayload().(type) {
	case *pb.ClientMessage_Play:
		m.world.Play(id, cleanName(payload.Play.GetName(), uint32(p)))
		m.recognize(id)
	case *pb.ClientMessage_Propose:
		m.propose(id, payload.Propose.GetText())
	case *pb.ClientMessage_Say:
		if text := payload.Say.GetText(); m.say(id, text) {
			m.overhear(id, cleanLine(text, maxLine))
		}
	default:
	}
}

func (m *match) Apply(p netcode.PlayerID, in []float64, behind int) {
	m.world.Apply(game.PlayerID(p), inputOf(in), behind)
}

func (m *match) Step() {
	m.tick++
	if m.enactIn > 0 {
		m.enactIn--
		if m.enactIn == 0 {
			m.enact()
		}
	}
	m.staff()
	m.gossip()
	m.world.Step()
	news, rosterChanged := m.world.TakeNews()
	for _, n := range news {
		m.witness(n)
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Obituary{Obituary: &pb.Obituary{
			Victim: uint32(n.Victim), Killer: uint32(n.By.Player), Cause: causeOf(n.By.Cause),
			Gun: uint32(n.By.Gun), Dethroned: n.Dethroned, What: n.By.What, Points: uint32(n.Points), //nolint:gosec // a small index
		}}})
	}
	for _, warning := range m.world.TakeWarnings() {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Mischief{
			Mischief: &pb.Mischief{Kind: uint32(warning.Kind), Player: uint32(warning.Who)}, //nolint:gosec // a small index
		}})
	}
	m.tellLaws()
	if rosterChanged {
		m.broadcast(&pb.ServerMessage{Payload: &pb.ServerMessage_Roster{Roster: m.roster()}})
	}
}

func (m *match) Capture(p netcode.PlayerID, s *netcode.Snapshot) {
	m.see(m.world.See(game.PlayerID(p)), s)
}

func (m *match) roster() *pb.Roster {
	roster := &pb.Roster{Leader: uint32(m.world.Leader())}
	for _, s := range m.world.Seats() {
		if s.Name == "" {
			continue // only watches
		}
		roster.Entries = append(roster.Entries, &pb.RosterEntry{
			Id: uint32(s.ID), Name: s.Name, Kills: uint32(s.Kills), Streak: uint32(s.Streak), Bot: s.Bot, //nolint:gosec // never negative
		})
	}
	return roster
}

func (m *match) broadcast(message *pb.ServerMessage) { m.host.Broadcast(encoded(message)) }

func (m *match) send(to netcode.PlayerID, message *pb.ServerMessage) {
	m.host.Send(to, encoded(message))
}

func encoded(message *pb.ServerMessage) []byte {
	data, err := proto.Marshal(message)
	if err != nil {
		panic(err) // names are valid UTF-8, so a message always encodes
	}
	return data
}

func causeOf(c game.Cause) pb.Cause {
	switch c {
	case game.ByBullet:
		return pb.Cause_CAUSE_BULLET
	case game.ByRicochet:
		return pb.Cause_CAUSE_RICOCHET
	case game.ByBlast:
		return pb.Cause_CAUSE_BLAST
	case game.ByDaemon:
		return pb.Cause_CAUSE_DAEMON
	case game.ByCrawler:
		return pb.Cause_CAUSE_CRAWLER
	case game.ByClown:
		return pb.Cause_CAUSE_CLOWN
	case game.ByCrab:
		return pb.Cause_CAUSE_CRAB
	case game.ByPython:
		return pb.Cause_CAUSE_PYTHON
	case game.ByElephant:
		return pb.Cause_CAUSE_ELEPHANT
	case game.BySky:
		return pb.Cause_CAUSE_SKY
	case game.ByPod:
		return pb.Cause_CAUSE_POD
	case game.ByCreature:
		return pb.Cause_CAUSE_CREATURE
	case game.ByLaw:
		return pb.Cause_CAUSE_LAW
	default:
		return pb.Cause_CAUSE_UNSPECIFIED
	}
}
