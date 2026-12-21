package a

import (
	"compress/gzip"
	"errors"
	"os"
)

func create(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close() // want `^defer f\.Close\(\) discards the error of closing a file opened with os.Create`
	_, err = f.WriteString("x")
	return err
}

func createTemp() error {
	f, err := os.CreateTemp("", "x")
	if err != nil {
		return err
	}
	defer f.Close() // want `^defer f\.Close\(\) discards the error of closing a file opened with os.CreateTemp`
	return nil
}

func appendTo(path string) error {
	f, err := os.OpenFile(path, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	defer f.Close() // want `^defer f\.Close\(\) discards the error of closing a file opened with os.OpenFile`
	return nil
}

func readWrite(path string) error {
	f, err := os.OpenFile(path, os.O_RDWR, 0)
	if err != nil {
		return err
	}
	defer f.Close() // want `^defer f\.Close\(\) discards the error of closing a file opened with os.OpenFile`
	return nil
}

func readOnlyOpenFile(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

func read(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

func runtimeFlag(path string, flag int) error {
	f, err := os.OpenFile(path, flag, 0)
	if err != nil {
		return err
	}
	defer f.Close()
	return nil
}

func closedOnSuccess(path string) (err error) {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		if cerr := f.Close(); err == nil {
			err = cerr
		}
	}()
	_, err = f.WriteString("x")
	return err
}

func bareClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, err = f.WriteString("x")
	f.Close() // want `^f\.Close\(\) discards the error of closing a file opened with os.Create: close it on the success path and return the error \(err-check\)`
	return err
}

func blankClose(path string) error {
	f, err := os.CreateTemp("", "x")
	if err != nil {
		return err
	}
	_ = f.Close() // want `^_ = f\.Close\(\) discards the error of closing a file opened with os.CreateTemp`
	return nil
}

func blankCloseOpenFile(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE, 0o600)
	if err != nil {
		return err
	}
	_ = f.Close() // want `^_ = f\.Close\(\) discards the error of closing a file opened with os.OpenFile`
	return nil
}

func deferredBlankClosure(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }() // want `^_ = f\.Close\(\) discards the error of closing a file opened with os.Create`
	return nil
}

func deferredMultiLineClosure(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		_ = f.Close() // want `^_ = f\.Close\(\) discards the error of closing a file opened with os.Create`
	}()
	return nil
}

func deferredBareClosure(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer func() {
		f.Close() // want `^f\.Close\(\) discards the error of closing a file opened with os.Create`
	}()
	return nil
}

func ifErrClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	if err := f.Close(); err != nil {
		return err
	}
	return nil
}

func returnClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	return f.Close()
}

func joinClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	_, werr := f.WriteString("x")
	return errors.Join(werr, f.Close())
}

func assignedClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	cerr := f.Close()
	return cerr
}

func readBlankClose(path string) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	_ = f.Close()
	return nil
}

func readOnlyBareClose(path string) error {
	f, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return err
	}
	f.Close()
	return nil
}

func runtimeFlagBlankClose(path string, flag int) error {
	f, err := os.OpenFile(path, flag, 0)
	if err != nil {
		return err
	}
	_ = f.Close()
	return nil
}

func gzipWriterBlankClose(path string) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	zw := gzip.NewWriter(f)
	_ = zw.Close()
	return f.Close()
}
