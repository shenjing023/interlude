package localmedia

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/Eyevinn/mp4ff/mp4"
)

func TestRemuxLocalFixture(t *testing.T) {
	in, err := os.ReadFile("testdata/sine-and-bars.mp4")
	if err != nil {
		t.Fatal(err)
	}
	var dst bytes.Buffer
	d, err := ExtractAAC(bytes.NewReader(in), int64(len(in)), &dst)
	if err != nil || d < time.Second || d > 2*time.Second {
		t.Fatal(d, err)
	}
	f, err := mp4.DecodeFile(bytes.NewReader(dst.Bytes()))
	if err != nil {
		t.Fatal(err)
	}
	source, err := mp4.DecodeFile(bytes.NewReader(in))
	if err != nil {
		t.Fatal(err)
	}
	if len(source.Moov.Traks) != 2 || len(f.Moov.Traks) != 1 || f.Moov.Traks[0].Mdia.Hdlr.HandlerType != "soun" || f.Ftyp.MajorBrand() != "M4A " {
		t.Fatal("export is not audio-only")
	}
	tr := f.Moov.Traks[0]
	for _, sourceTrack := range source.Moov.Traks {
		if sourceTrack.Mdia.Hdlr.HandlerType != "soun" {
			continue
		}
		orig := sourceTrack.Mdia.Minf.Stbl
		out := tr.Mdia.Minf.Stbl
		// Compare every AAC sample's compressed bytes, not just its size.
		var total uint64
		for j, sourceOffset := range orig.Stco.ChunkOffset {
			c := orig.Stsc.GetChunk(uint32(j + 1))
			n, err := orig.Stsz.GetTotalSampleSize(c.StartSampleNr, c.StartSampleNr+c.NrSamples-1)
			if err != nil {
				t.Fatal(err)
			}
			got := uint64(out.Stco.ChunkOffset[j])
			a := in[uint64(sourceOffset) : uint64(sourceOffset)+n]
			b := dst.Bytes()[got : got+n]
			if !bytes.Equal(a, b) {
				t.Fatal("audio samples changed")
			}
			total += n
		}
		if total != uint64(len(f.Mdat.Data)) {
			t.Fatalf("unexpected output audio length: %d", total)
		}
	}
	if _, err = ExtractAAC(bytes.NewReader(in[:24]), int64(24), io.Discard); err == nil {
		t.Fatal("truncated file accepted")
	}
}
func TestImportedMusicSharedBetweenViews(t *testing.T) {
	dir := t.TempDir()
	l, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	song, err := l.Import("testdata/sine-and-bars.mp4", "原唱片段.MP4", true)
	if err != nil || song.LengthMS < 1000 || song.Title != "原唱片段" {
		t.Fatal(song, err)
	}
	if err = l.Like(song.ID); err != nil {
		t.Fatal(err)
	}
	restored, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	got, ok := restored.Get(song.ID)
	if !ok || !got.Liked || filepath.Ext(restored.Path(got)) != ".m4a" {
		t.Fatal(got)
	}
	if err = restored.Remove(song.ID); err != nil {
		t.Fatal(err)
	}
	if _, err = os.Stat(restored.Path(got)); !os.IsNotExist(err) {
		t.Fatal("app's copy was not removed")
	}
	if _, err = os.Stat("testdata/sine-and-bars.mp4"); err != nil {
		t.Fatal("source must be unchanged")
	}
}
