package exercises

import (
	"bytes"
	"errors"
	"slices"
	"strings"
	"testing"
)

func TestWriteLog(t *testing.T) {
	recs := []Record{{0, 12, 1.5}, {1, 11.95, 1.52}}
	var buf bytes.Buffer
	if err := WriteLog(&buf, recs); err != nil {
		t.Fatalf("WriteLog 回傳錯誤：%v", err)
	}
	want := "second,volt,amp\n0,12.000,1.500\n1,11.950,1.520\n"
	if buf.String() != want {
		t.Errorf("WriteLog 輸出：\n%s\n應該是：\n%s", buf.String(), want)
	}
}

func TestRoundTrip(t *testing.T) {
	recs := []Record{{0, 12, 1.5}, {1, 11.95, 1.52}, {2, 12.1, 1.55}}
	var buf bytes.Buffer
	if err := WriteLog(&buf, recs); err != nil {
		t.Fatalf("WriteLog 回傳錯誤：%v", err)
	}
	got, err := ReadLog(&buf)
	if err != nil {
		t.Fatalf("ReadLog 回傳錯誤：%v", err)
	}
	if !slices.Equal(got, recs) {
		t.Errorf("寫入再讀回 = %v，應該是 %v", got, recs)
	}
}

func TestReadLogHeaderOnly(t *testing.T) {
	got, err := ReadLog(strings.NewReader("second,volt,amp\n"))
	if err != nil || len(got) != 0 {
		t.Errorf("只有表頭時應該回傳 ([], nil)，實際 (%v, %v)", got, err)
	}
}

func TestReadLogBadFormat(t *testing.T) {
	bad := []string{
		"second,volt,amp\n0,abc,1.5\n",
		"second,volt,amp\nx,12,1.5\n",
		"second,volt,amp\n0,12\n",
	}
	for _, in := range bad {
		if got, err := ReadLog(strings.NewReader(in)); err == nil || got != nil {
			t.Errorf("ReadLog(%q) 應該回傳 (nil, error)，實際 (%v, %v)", in, got, err)
		}
	}
}

func TestReadLogRange(t *testing.T) {
	in := "second,volt,amp\n0,12.000,1.0\n1,45.000,1.0\n"
	_, err := ReadLog(strings.NewReader(in))
	var re *RangeError
	if !errors.As(err, &re) {
		t.Fatalf("電壓 45 V 超出量程，應該回傳 *RangeError，實際 %v", err)
	}
	if re.Line != 3 || re.Volt != 45 {
		t.Errorf("RangeError = %+v，應該是 Line=3 Volt=45", *re)
	}
}
