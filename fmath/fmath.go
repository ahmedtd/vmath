// Copyright 2011 Arne Vansteenkiste. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file in this directory.

// Package fmath provides float32 counterparts of functions in package math.
//
// It is a subset of github.com/barnex/fmath, copied from version
// v0.0.0-20150108074215-ec9671f295c2 (commit ec9671f295c2), and keeps that
// project's BSD license, unlike the rest of this module.
//
// Changes from the original: only the functions and constants that this module
// and its users need are included, they are gathered into one file, and their
// comments are edited. The assembly implementation of Sqrtf is left out: it
// exists only for amd64, and the original does not compile on other
// architectures because of it.
package fmath

import "math"

// Pi is the ratio of a circle's circumference to its diameter.
const Pi = 3.14159265358979323846264338327950288419716939937510582097494459 // https://oeis.org/A000796

// Abs is the float32 version of math.Abs.
func Abs(x float32) float32 {
	return float32(math.Abs(float64(x)))
}

// Atan2 is the float32 version of math.Atan2. As there, the first argument is
// the y coordinate.
func Atan2(y, x float32) float32 {
	return float32(math.Atan2(float64(y), float64(x)))
}

// Ceil is the float32 version of math.Ceil.
func Ceil(x float32) float32 {
	return float32(math.Ceil(float64(x)))
}

// Cos is the float32 version of math.Cos.
func Cos(x float32) float32 {
	return float32(math.Cos(float64(x)))
}

// Floor is the float32 version of math.Floor.
func Floor(x float32) float32 {
	return float32(math.Floor(float64(x)))
}

// Sin is the float32 version of math.Sin.
func Sin(x float32) float32 {
	return float32(math.Sin(float64(x)))
}

// Sqrt is the float32 version of math.Sqrt.
func Sqrt(x float32) float32 {
	return float32(math.Sqrt(float64(x)))
}
