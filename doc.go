// Package totonoi implements a pipeline that turns messy speech-to-text
// into a prompt for AI coding agents:
//
//	input → polish → output
//
// Input is text today (CLI arguments or stdin). AudioPath on Input is
// reserved so a later release can accept a voice file and run OpenAI's
// transcription API before polishing. Transcription is not implemented yet.
package totonoi
