package main

import "fmt"

// Прокси
type GameServer interface {
	Connect(playerName string)
}
type RealGameServer struct{}

func (s *RealGameServer) Connect(playerName string) {
	fmt.Printf("%s подключился к игровому серверу\n", playerName)
}

type GameServerProxy struct {
	server *RealGameServer
	banned map[string]bool
}

func NewGameServerProxy() *GameServerProxy {
	return &GameServerProxy{
		server: &RealGameServer{},
		banned: map[string]bool{
			"Cheater": true,
		},
	}
}

func (p *GameServerProxy) Connect(playerName string) {
	if p.banned[playerName] {
		fmt.Printf("Доступ запрещён: игрок %s заблокирован\n", playerName)
		return
	}

	fmt.Println("Проверка доступа выполнена")
	p.server.Connect(playerName)
}
func TestProxy() {
	fmt.Println("Прокси")

	server := NewGameServerProxy()

	server.Connect("Archer")
	server.Connect("Cheater")
}

// Мост

type Weapon interface {
	Use()
}
type Sword struct{}

func (s *Sword) Use() {
	fmt.Println("атака мечом")
}

type Bow struct{}

func (b *Bow) Use() {
	fmt.Println("Выстрел из лука")
}

type Hero struct {
	name   string
	weapon Weapon
}

func NewHero(name string, weapon Weapon) *Hero {
	return &Hero{
		name:   name,
		weapon: weapon,
	}
}

func (h *Hero) Attack() {
	fmt.Printf("%s: ", h.name)
	h.weapon.Use()
}
func (h *Hero) SetWeapon(weapon Weapon) {
	h.weapon = weapon
}
func TestBridge() {
	fmt.Println("\n Мост")

	hero := NewHero("Hero", &Sword{})
	hero.Attack()
	hero.SetWeapon(&Bow{})
	hero.Attack()
}

// Адаптер
type Attacker interface {
	Attack()
}

type Archer struct{}

func (a *Archer) Attack() {
	fmt.Println("Лучник атакует")
}

type OldMage struct{}

func (m *OldMage) CastSpell() {
	fmt.Println("Старый маг использует заклинание")
}

type MageAdapter struct {
	mage *OldMage
}

func NewMageAdapter(mage *OldMage) *MageAdapter {
	return &MageAdapter{
		mage: mage,
	}
}
func (a *MageAdapter) Attack() {
	a.mage.CastSpell()
}

func PerformAttack(attacker Attacker) {
	attacker.Attack()
}
func TestAdapter() {
	fmt.Println("\n Адаптер")
	archer := &Archer{}
	PerformAttack(archer)

	oldMage := &OldMage{}
	adapter := NewMageAdapter(oldMage)

	PerformAttack(adapter)
}
func main() {
	TestProxy()
	TestBridge()
	TestAdapter()
}
