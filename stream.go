package ftfy

import (
	"bufio"
	"io"
)

func FixReader(r io.Reader, w io.Writer, cfg Config) error {
	br := bufio.NewReader(r)
	bw := bufio.NewWriter(w)

	for {
		line, err := br.ReadString('\n')
		if line != "" {
			if _, werr := bw.WriteString(FixTextWith(line, cfg)); werr != nil {
				return werr
			}
		}
		if err == io.EOF {
			return bw.Flush()
		}
		if err != nil {
			return err
		}
	}
}
