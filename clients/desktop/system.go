package main

// SystemService restarts the application.
type SystemService struct {
	h         *holder
	customDir bool // --config-dir was given
	quit      func()
}

// RestartElevated restarts the application with administrator rights
// (Windows only). The new process waits for this one to exit, which releases
// the single instance lock.
func (s *SystemService) RestartElevated() error {
	dir := ""
	if s.customDir {
		dir = s.h.dir
	}
	if err := relaunchElevated(dir); err != nil {
		return err
	}
	go s.quit()
	return nil
}
