package impl

func (g *Grotto) log(lvl logLevel, msg string, args ...any) {
	if g.logger != nil {
		switch lvl {
		case _debug:
			g.logger.Debug("pondgrotto: "+msg, args...)
		case _info:
			g.logger.Info("pondgrotto: "+msg, args...)
		case _warn:
			g.logger.Warn("pondgrotto: "+msg, args...)
		case _error:
			g.logger.Error("pondgrotto: "+msg, args...)
		default:
			g.logger.Debug("pondgrotto: "+msg, args...)
		}
	}
}
