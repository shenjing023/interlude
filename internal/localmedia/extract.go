// Package localmedia imports files expressly selected by the user. No operation
// in this package accepts a network URL or removes copy protection.
package localmedia

import (
	"encoding/binary"
	"errors"
	"io"
	"time"

	"github.com/Eyevinn/mp4ff/mp4"
)

const MaxFileSize int64 = 350 << 20
const maxMoov uint64 = 12 << 20

var (
	ErrFormat = errors.New("仅支持含未加密 AAC 音轨的普通 MP4 或 M4A")
	ErrSize   = errors.New("文件为空或超过 350 MB")
)

type span struct{ start, n uint64 }

// ExtractAAC writes a seekable M4A containing only the first unencrypted AAC
// track. It reuses AAC sample bytes and timing/edit lists without transcoding.
// r must describe exactly size bytes of a user-picked, regular, local file.
func ExtractAAC(r io.ReaderAt, size int64, dst io.Writer) (duration time.Duration, err error) {
	if size < 16 || size > MaxFileSize {
		return 0, ErrSize
	}
	// Limit the metadata a third-party decoder can allocate, before decoding it.
	// Walk only top-level atoms here; mp4ff parses the bounded moov.
	var movie, payload span
	numBoxes := 0
	for offset := int64(0); offset < size; {
		numBoxes++
		if numBoxes > 4096 {
			return 0, ErrFormat
		}
		var hdr [16]byte
		if _, err = r.ReadAt(hdr[:8], offset); err != nil {
			return 0, ErrFormat
		}
		n, h := uint64(binary.BigEndian.Uint32(hdr[:4])), uint64(8)
		if n == 1 {
			if _, err = r.ReadAt(hdr[8:], offset+8); err != nil {
				return 0, ErrFormat
			}
			n, h = binary.BigEndian.Uint64(hdr[8:]), 16
		} else if n == 0 {
			n = uint64(size - offset)
		}
		if n < h || n > uint64(size-offset) {
			return 0, ErrFormat
		}
		switch string(hdr[4:8]) {
		case "moov":
			if movie.n != 0 || n > maxMoov {
				return 0, ErrFormat
			}
			movie = span{uint64(offset), n}
		case "mdat":
			if payload.n != 0 {
				return 0, ErrFormat
			}
			payload = span{uint64(offset) + h, n - h}
		case "moof":
			return 0, ErrFormat
		}
		offset += int64(n)
	}
	if movie.n == 0 || payload.n == 0 {
		return 0, ErrFormat
	}
	// Some malformed ancillary sample metadata can panic in the library.
	// Reject the import and remove the staged output rather than crash the app.
	defer func() {
		if recover() != nil {
			duration, err = 0, ErrFormat
		}
	}()
	box, err := mp4.DecodeBox(movie.start, io.NewSectionReader(r, int64(movie.start), int64(movie.n)))
	mv, ok := box.(*mp4.MoovBox)
	if err != nil || !ok || mv.Mvhd == nil || mv.Mvhd.Timescale == 0 || mv.Mvex != nil {
		return 0, ErrFormat
	}
	for _, t := range mv.Traks {
		if t.Tkhd == nil || t.Mdia == nil || t.Mdia.Hdlr == nil || t.Mdia.Hdlr.HandlerType != "soun" {
			continue
		}
		result, err := writeAAC(r, payload, mv.Mvhd, t, dst)
		if err == nil {
			return result, nil
		}
		if !errors.Is(err, ErrFormat) {
			return 0, err
		}
	}
	return 0, ErrFormat
}

func writeAAC(r io.ReaderAt, payload span, original *mp4.MvhdBox, t *mp4.TrakBox, w io.Writer) (time.Duration, error) {
	md := t.Mdia
	if md.Mdhd == nil || md.Mdhd.Timescale == 0 || md.Minf == nil || md.Minf.Dinf == nil || md.Minf.Dinf.Dref == nil || md.Minf.Stbl == nil || md.Minf.Smhd == nil {
		return 0, ErrFormat
	}
	st := md.Minf.Stbl
	if st.Stsd == nil || len(st.Stsd.Children) != 1 || st.Stsc == nil || len(st.Stsc.Entries) == 0 || st.Stsz == nil || st.Stts == nil || st.Saio != nil || st.Saiz != nil {
		return 0, ErrFormat
	}
	e, ok := st.Stsd.Children[0].(*mp4.AudioSampleEntryBox)
	if !ok || e.Type() != "mp4a" || e.Esds == nil || e.Sinf != nil || e.DataReferenceIndex != 1 || e.QuickTimeVersion != 0 {
		return 0, ErrFormat
	}
	for _, child := range e.Children {
		if child.Type() != "esds" && child.Type() != "btrt" {
			return 0, ErrFormat
		}
	}
	refs := md.Minf.Dinf.Dref.Children
	if len(refs) != 1 {
		return 0, ErrFormat
	}
	u, ok := refs[0].(*mp4.URLBox)
	if !ok || u.Flags&1 == 0 || u.Location != "" {
		return 0, ErrFormat
	}
	var count int
	switch {
	case st.Stco != nil && st.Co64 == nil:
		count = len(st.Stco.ChunkOffset)
	case st.Co64 != nil && st.Stco == nil:
		count = len(st.Co64.ChunkOffset)
	default:
		return 0, ErrFormat
	}
	samples := st.Stsz.SampleNumber
	if count == 0 || count > 1600000 || samples == 0 || samples > 1600000 {
		return 0, ErrFormat
	}
	if st.Stsc.Entries[0].FirstChunk != 1 {
		return 0, ErrFormat
	}
	var prev uint32
	for _, entry := range st.Stsc.Entries {
		if entry.FirstChunk <= prev || uint64(entry.FirstChunk) > uint64(count) || entry.SamplesPerChunk == 0 {
			return 0, ErrFormat
		}
		prev = entry.FirstChunk
	}
	for _, id := range st.Stsc.SampleDescriptionID {
		if id != 1 {
			return 0, ErrFormat
		}
	}
	var num, total uint64
	chunks := make([]span, count)
	for i := range chunks {
		chunk := st.Stsc.GetChunk(uint32(i + 1))
		if uint64(chunk.StartSampleNr) != num+1 || num+uint64(chunk.NrSamples) > uint64(samples) {
			return 0, ErrFormat
		}
		var off, n uint64
		if st.Stco != nil {
			off = uint64(st.Stco.ChunkOffset[i])
		} else {
			off = st.Co64.ChunkOffset[i]
		}
		for j := uint32(0); j < chunk.NrSamples; j++ {
			n += uint64(st.Stsz.GetSampleSize(int(num + uint64(j) + 1)))
		}
		if n == 0 || off < payload.start || off > payload.start+payload.n || n > payload.start+payload.n-off || n > payload.n-total {
			return 0, ErrFormat
		}
		chunks[i] = span{off, n}
		num += uint64(chunk.NrSamples)
		total += n
	}
	if num != uint64(samples) || total == 0 {
		return 0, ErrFormat
	}
	dur := float64(t.Tkhd.Duration) / float64(original.Timescale)
	if dur <= 0 || dur > float64((12*time.Hour)/time.Second) {
		return 0, ErrFormat
	}
	ft := mp4.NewFtyp("M4A ", 0, []string{"M4A ", "isom", "mp42"})
	header := *original
	header.Duration = t.Tkhd.Duration
	header.CreationTime, header.ModificationTime = 0, 0
	header.NextTrackID = t.Tkhd.TrackID + 1
	newTrack := &mp4.TrakBox{}
	trackHead := *t.Tkhd
	trackHead.CreationTime, trackHead.ModificationTime = 0, 0
	newTrack.AddChild(&trackHead)
	if t.Edts != nil {
		newTrack.AddChild(t.Edts)
	}
	newMdia := &mp4.MdiaBox{}
	newTrack.AddChild(newMdia)
	mediaHead := *md.Mdhd
	mediaHead.CreationTime, mediaHead.ModificationTime = 0, 0
	newMdia.AddChild(&mediaHead)
	newMdia.AddChild(md.Hdlr)
	minf := &mp4.MinfBox{}
	newMdia.AddChild(minf)
	minf.AddChild(md.Minf.Smhd)
	minf.AddChild(md.Minf.Dinf)
	table := mp4.NewStblBox()
	minf.AddChild(table)
	coords := &mp4.StcoBox{ChunkOffset: make([]uint32, count)}
	for _, child := range st.Children {
		switch child.Type() {
		case "stco", "co64":
			table.AddChild(coords)
		case "stsd", "stts", "stsc", "stsz", "ctts", "sbgp", "sgpd", "stss", "sdtp":
			table.AddChild(child)
		}
	}
	movie := &mp4.MoovBox{}
	movie.AddChild(&header)
	movie.AddChild(newTrack)
	at := ft.Size() + movie.Size() + 8
	for i, c := range chunks {
		if at > uint64(^uint32(0)) {
			return 0, ErrFormat
		}
		coords.ChunkOffset[i] = uint32(at)
		at += c.n
	}
	if err := ft.Encode(w); err != nil {
		return 0, err
	}
	if err := movie.Encode(w); err != nil {
		return 0, err
	}
	if err := mp4.EncodeHeaderWithSize("mdat", total+8, false, w); err != nil {
		return 0, err
	}
	buf := make([]byte, 64<<10)
	for _, c := range chunks {
		if _, err := io.CopyBuffer(w, io.NewSectionReader(r, int64(c.start), int64(c.n)), buf); err != nil {
			return 0, err
		}
	}
	return time.Duration(dur * float64(time.Second)), nil
}
