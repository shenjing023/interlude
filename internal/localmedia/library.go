package localmedia

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

type Song struct {
	ID       string `json:"id"`
	Title    string `json:"title"`
	LengthMS int64  `json:"lengthMs,omitempty"`
	Liked    bool   `json:"liked,omitempty"`
	File     string `json:"file"`
}

var fileID = regexp.MustCompile(`^[a-f0-9]{32}\.(m4a|mp3|wav|flac)$`)

var ErrLibraryReadOnly = errors.New("曲库索引无法读取，原音频仍保留。恢复索引后再导入或修改。")

const maxIndex = 256 << 10

type Library struct {
	dir   string
	fault bool
	Songs []Song
}

func (l *Library) ReadOnly() bool { return l.fault }

func Open(dir string) (*Library, error) {
	l := &Library{dir: dir}
	if dir == "" {
		return l, nil
	}
	f, err := os.Open(filepath.Join(dir, "songs.json"))
	if errors.Is(err, os.ErrNotExist) {
		return l, nil
	}
	if err != nil {
		l.fault = true
		return l, ErrLibraryReadOnly
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxIndex+1))
	if err != nil || len(data) > maxIndex || json.Unmarshal(data, &l.Songs) != nil {
		l.fault = true
		l.Songs = nil
		return l, ErrLibraryReadOnly
	}
	var clean []Song
	for _, s := range l.Songs {
		if !fileID.MatchString(s.File) || s.ID != strings.SplitN(s.File, ".", 2)[0] || s.Title == "" {
			continue
		}
		if st, err := os.Stat(l.Path(s)); err == nil && st.Mode().IsRegular() {
			clean = append(clean, s)
		}
	}
	l.Songs = clean
	return l, nil
}

func (l *Library) Path(s Song) string {
	if !fileID.MatchString(s.File) {
		return ""
	}
	return filepath.Join(l.dir, s.File)
}

func (l *Library) save() error {
	if l.ReadOnly() {
		return ErrLibraryReadOnly
	}
	if l.dir == "" {
		return errors.New("设备未提供应用数据目录")
	}
	f, err := os.CreateTemp(l.dir, ".songs-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	if err = json.NewEncoder(f).Encode(l.Songs); err != nil {
		f.Close()
		return err
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), filepath.Join(l.dir, "songs.json"))
}

func (l *Library) Import(path, name string, video bool) (Song, error) {
	var song Song
	if l.ReadOnly() {
		return song, ErrLibraryReadOnly
	}
	if l.dir == "" {
		return song, errors.New("无法存储本地媒体")
	}
	if len(l.Songs) >= 300 {
		return song, errors.New("本地曲库最多 300 首，请先移除旧曲目")
	}
	ext := strings.ToLower(filepath.Ext(name))
	if video {
		if ext != ".mp4" && ext != ".mov" {
			return song, ErrFormat
		}
		ext = ".m4a"
	} else if ext != ".m4a" && ext != ".mp3" && ext != ".wav" && ext != ".flac" {
		return song, errors.New("请选 MP3、M4A、WAV 或 FLAC 文件")
	}
	in, err := os.Open(path)
	if err != nil {
		return song, errors.New("无法读取选中的文件")
	}
	defer in.Close()
	stat, err := in.Stat()
	if err != nil || !stat.Mode().IsRegular() || stat.Size() < 16 || stat.Size() > MaxFileSize {
		return song, ErrSize
	}
	if err = os.MkdirAll(l.dir, 0700); err != nil {
		return song, err
	}
	var id [16]byte
	if _, err = rand.Read(id[:]); err != nil {
		return song, err
	}
	song.ID = hex.EncodeToString(id[:])
	song.File = song.ID + ext
	title := []rune(strings.TrimSpace(strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))))
	if len(title) > 120 {
		title = title[:120]
	}
	song.Title = string(title)
	if song.Title == "" {
		song.Title = "未命名音频"
	}
	f, err := os.CreateTemp(l.dir, ".import-*")
	if err != nil {
		return song, err
	}
	defer os.Remove(f.Name())
	var duration time.Duration
	if video || ext == ".m4a" {
		duration, err = ExtractAAC(in, stat.Size(), f)
	} else {
		if !validAudioHeader(in, ext) {
			f.Close()
			return song, errors.New("文件内容与音频类型不符")
		}
		var n int64
		n, err = io.Copy(f, io.NewSectionReader(in, 0, stat.Size()))
		if err == nil && n != stat.Size() {
			err = io.ErrUnexpectedEOF
		}
	}
	ce := f.Close()
	if err != nil {
		return song, err
	}
	if ce != nil {
		return song, ce
	}
	song.LengthMS = duration.Milliseconds()
	if err = os.Rename(f.Name(), l.Path(song)); err != nil {
		return song, err
	}
	l.Songs = append(l.Songs, song)
	if err = l.save(); err != nil {
		l.Songs = l.Songs[:len(l.Songs)-1]
		os.Remove(l.Path(song))
		return song, err
	}
	return song, nil
}

func validAudioHeader(r io.ReaderAt, ext string) bool {
	var h [12]byte
	if _, err := r.ReadAt(h[:], 0); err != nil {
		return false
	}
	switch ext {
	case ".mp3":
		return string(h[:3]) == "ID3" || (h[0] == 0xff && h[1]&0xe0 == 0xe0 && h[1]&0x06 != 0)
	case ".flac":
		return string(h[:4]) == "fLaC"
	case ".wav":
		return (string(h[:4]) == "RIFF" || string(h[:4]) == "RF64") && string(h[8:12]) == "WAVE"
	}
	return false
}

func (l *Library) Get(id string) (Song, bool) {
	for _, s := range l.Songs {
		if s.ID == id {
			return s, true
		}
	}
	return Song{}, false
}

func (l *Library) Like(id string) error {
	if l.ReadOnly() {
		return ErrLibraryReadOnly
	}
	for i, s := range l.Songs {
		if s.ID == id {
			l.Songs[i].Liked = !s.Liked
			if err := l.save(); err != nil {
				l.Songs[i] = s
				return err
			}
			return nil
		}
	}
	return errors.New("曲目不存在")
}

func (l *Library) Remove(id string) error {
	if l.ReadOnly() {
		return ErrLibraryReadOnly
	}
	for i, s := range l.Songs {
		if s.ID == id {
			old := l.Songs
			l.Songs = append(append([]Song(nil), old[:i]...), old[i+1:]...)
			if err := l.save(); err != nil {
				l.Songs = old
				return err
			}
			_ = os.Remove(l.Path(s))
			return nil
		}
	}
	return errors.New("曲目不存在")
}

// Clone is used before moving a single import off the UI thread.
func (l *Library) Clone() *Library {
	return &Library{dir: l.dir, fault: l.fault, Songs: append([]Song(nil), l.Songs...)}
}

func PublicError(err error) error {
	if errors.Is(err, ErrLibraryReadOnly) {
		return ErrLibraryReadOnly
	}
	if err == nil {
		return nil
	}
	if errors.Is(err, ErrFormat) || errors.Is(err, ErrSize) {
		return err
	}
	// Filesystem and decoder paths must not appear in Android UI messages.
	switch err.Error() {
	case "请选 MP3、M4A、WAV 或 FLAC 文件", "文件内容与音频类型不符", "本地曲库最多 300 首，请先移除旧曲目", "无法读取选中的文件", "无法存储本地媒体":
		return err
	default:
		return errors.New("导入失败，请检查文件是否完整以及设备剩余存储")
	}
}
