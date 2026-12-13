/*******************************************************************************
 * Copyright (c) 2024 Synecdoque
 *
 * Permission is hereby granted, free of charge, to any person obtaining a copy
 * of this software and associated documentation files (the "Software"), to deal
 * in the Software without restriction, including without limitation the rights
 * to use, copy, modify, merge, publish, distribute, sublicense, and/or sell
 * copies of the Software, subject to the following conditions:
 *
 * The software is licensed under the MIT License. See the LICENSE file in this repository for details.
 *
 * Contributors:
 *   Jan A. van Deventer, Luleå - initial implementation
 *   Thomas Hedeler, Hamburg - initial implementation
 ***************************************************************************SDG*/

package forms

// Signals: a single value with its unit and the moment it was taken.

import (
	"encoding/xml"
	"reflect"
	"time"
)

// SignalA is a single analog signal that has been digitized at a given time (timestamp)
type SignalA_v1a struct {
	XMLName   xml.Name  `json:"-" xml:"SignalA"`
	Value     float64   `json:"value" xml:"value"`
	Unit      string    `json:"unit" xml:"unit"`
	Timestamp time.Time `json:"timestamp" xml:"timestamp"`
	Version   string    `json:"version" xml:"version"`
}

// NewForm creates a new form of type SignalA
func (sig *SignalA_v1a) NewForm() Form {
	sig.Version = "SignalA_v1.0"
	return sig
}

// FormVersion returns the version of the form
func (sig *SignalA_v1a) FormVersion() string {
	return sig.Version
}

// Register SignalA_v1a in the formTypeMap
func init() {
	FormTypeMap["SignalA_v1.0"] = reflect.TypeOf(SignalA_v1a{})
}

// SignalB is a single binary signal recorded at a given time (timestamp)
type SignalB_v1a struct {
	XMLName   xml.Name  `json:"-" xml:"SignalB"`
	Value     bool      `json:"value" xml:"value"`
	Timestamp time.Time `json:"timestamp" xml:"timestamp"`
	Version   string    `json:"version" xml:"version"`
}

// NewForm creates a new form of type SignalB
func (sig *SignalB_v1a) NewForm() Form {
	sig.Version = "SignalB_v1.0"
	return sig
}

// FormVersion returns the version of the form
func (sig *SignalB_v1a) FormVersion() string {
	return sig.Version
}

// Register SignalB_v1a in the formTypeMap
func init() {
	FormTypeMap["SignalB_v1.0"] = reflect.TypeOf(SignalB_v1a{})
}

// DistanceFrom says whether a binary signal has flipped since an earlier one:
// 1 if it has, 0 if not. A publisher then streams a binary input's edges
// rather than every sample, as it streams a measured value's changes rather
// than its readings. Without it a light beam polled twenty times a second sent
// every subscriber twenty events a second while nothing happened, because a
// form the publisher cannot compare is a change on every sample.
//
// Not comparable with anything but another binary signal.
func (sig *SignalB_v1a) DistanceFrom(earlier Form) (float64, bool) {
	prev, ok := earlier.(*SignalB_v1a)
	if !ok {
		return 0, false
	}
	if prev.Value != sig.Value {
		return 1, true
	}
	return 0, true
}

// UnitBearer is a form carrying a single value whose unit travels with it.
//
// Unit normalization in the consumption path works through this interface rather
// than on a concrete form, so the framework converts what it can understand and
// leaves everything else untouched. A form that does not declare a unit is not a
// form whose value can be converted.
type UnitBearer interface {
	GetUnit() string
	SetUnit(string)
	GetValue() float64
	SetValue(float64)
}

// Distancer is a form with more than one value whose change from an earlier
// sample can still be told as one number: how far it moved. A publisher
// measures a vector's change this way, as it measures a single value's by the
// difference, so a threshold means the same thing for both.
//
// The bool is false when the two cannot be compared, a different unit or frame
// for instance, and a publisher then counts the sample as a change.
type Distancer interface {
	DistanceFrom(earlier Form) (float64, bool)
}

// GetUnit returns the unit the value is expressed in.
func (sig *SignalA_v1a) GetUnit() string { return sig.Unit }

// SetUnit records the unit the value is expressed in.
func (sig *SignalA_v1a) SetUnit(u string) { sig.Unit = u }

// GetValue returns the digitised value.
func (sig *SignalA_v1a) GetValue() float64 { return sig.Value }

// SetValue replaces the digitised value.
func (sig *SignalA_v1a) SetValue(v float64) { sig.Value = v }
