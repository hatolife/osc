package main

import (
	"bytes"
	"testing"
)

func TestBuildMessageWithValues(t *testing.T) {
	got, err := buildMessage("/example", "ifs", []string{"12", "3.5", "text"})
	if err != nil {
		t.Fatal(err)
	}

	want := []byte{
		'/', 'e', 'x', 'a', 'm', 'p', 'l', 'e', 0, 0, 0, 0,
		',', 'i', 'f', 's', 0, 0, 0, 0,
		0, 0, 0, 12,
		0x40, 0x60, 0, 0,
		't', 'e', 'x', 't', 0, 0, 0, 0,
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("packet mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func TestBuildMessageWithValueLessTypes(t *testing.T) {
	got, err := buildMessage("/flags", "TFNI", nil)
	if err != nil {
		t.Fatal(err)
	}

	want := []byte{
		'/', 'f', 'l', 'a', 'g', 's', 0, 0,
		',', 'T', 'F', 'N', 'I', 0, 0, 0,
	}

	if !bytes.Equal(got, want) {
		t.Fatalf("packet mismatch\ngot:  %v\nwant: %v", got, want)
	}
}

func TestBuildMessageRejectsWrongValueCount(t *testing.T) {
	_, err := buildMessage("/example", "if", []string{"1"})
	if err == nil {
		t.Fatal("expected error")
	}
}
