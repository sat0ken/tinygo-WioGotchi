package gopher

import "unsafe"

// The save image is the raw Model, so its layout must match the C++ firmware
// (Model.h static_asserts). Each line fails to compile, on every target, if
// an offset or size moves: a negative array length is a compile error.
var (
	_ [unsafe.Offsetof(Pet{}.Poop) - 4]byte
	_ [4 - unsafe.Offsetof(Pet{}.Poop)]byte
	_ [unsafe.Offsetof(Pet{}.EggFound) - 6]byte
	_ [6 - unsafe.Offsetof(Pet{}.EggFound)]byte
	_ [unsafe.Offsetof(Pet{}.Since) - 8]byte
	_ [8 - unsafe.Offsetof(Pet{}.Since)]byte
	_ [unsafe.Offsetof(Pet{}.BugMinutes) - 62]byte
	_ [62 - unsafe.Offsetof(Pet{}.BugMinutes)]byte
	_ [unsafe.Offsetof(Pet{}.LastCare) - 64]byte
	_ [64 - unsafe.Offsetof(Pet{}.LastCare)]byte
	_ [unsafe.Sizeof(Pet{}) - 256]byte
	_ [256 - unsafe.Sizeof(Pet{})]byte
	_ [unsafe.Sizeof(Friend{}) - 40]byte
	_ [40 - unsafe.Sizeof(Friend{})]byte
	_ [unsafe.Offsetof(Model{}.ID) - 24]byte
	_ [24 - unsafe.Offsetof(Model{}.ID)]byte
	_ [unsafe.Offsetof(Model{}.Friends) - 320]byte
	_ [320 - unsafe.Offsetof(Model{}.Friends)]byte
	_ [unsafe.Offsetof(Model{}.Souvenirs) - LegacyModelSize]byte
	_ [LegacyModelSize - unsafe.Offsetof(Model{}.Souvenirs)]byte
	_ [unsafe.Offsetof(Model{}.CatchBest) - 20852]byte
	_ [20852 - unsafe.Offsetof(Model{}.CatchBest)]byte
	_ [unsafe.Sizeof(Model{}) - ModelSize]byte
	_ [ModelSize - unsafe.Sizeof(Model{})]byte
)
