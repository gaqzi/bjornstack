// Package roles has a file with a misspelled directive on each kind of
// declaration.
//
//bs:servce // want `^unknown directive //bs:servce \(roles\)$`
package roles

//bs:servce // want `^unknown directive //bs:servce \(roles\)$`
type UnknownType struct{}

//bs:servce // want `^unknown directive //bs:servce \(roles\)$`
const UnknownConst = 1

//bs:servce // want `^unknown directive //bs:servce \(roles\)$`
func UnknownFunc() {}
