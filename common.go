package main

func (s *ItemSettings) inheritFrom(parentSettings ItemSettings) {
	if len(s.Type) == 0 {
		s.Type = parentSettings.Type
	}
	s.Disabled = s.Disabled || parentSettings.Disabled
	s.AlertingDisabled = s.AlertingDisabled || parentSettings.AlertingDisabled
	s.CriticalDisabled = s.CriticalDisabled || parentSettings.CriticalDisabled
	s.WarningDisabled = s.WarningDisabled || parentSettings.WarningDisabled
	if len(s.Service) == 0 {
		s.Service = parentSettings.Service
	}
	if len(s.DatasourceUid) == 0 {
		s.DatasourceUid = parentSettings.DatasourceUid
	}
	if len(s.Ranges) == 0 {
		s.Ranges = parentSettings.Ranges
	}
	if !(s.Width > 0) {
		s.Width = parentSettings.Width
	}
	if !(s.Height > 0) {
		s.Height = parentSettings.Height
	}
}

func (s *ItemSettings) inheritItemSettings(parentSettings ItemSettings) *ItemSettings {
	s.inheritFrom(parentSettings)
	return s
}

func (s *DataRowColumnGroupItem) configureItemSettings(parentSettings ItemSettings) *DataRowColumnGroupItem {
	if len(s.Type) == 0 {
		s.Type = parentSettings.Type
	}
	s.Disabled = s.Disabled || parentSettings.Disabled
	s.AlertingDisabled = s.AlertingDisabled || parentSettings.AlertingDisabled
	s.CriticalDisabled = s.CriticalDisabled || parentSettings.CriticalDisabled
	s.WarningDisabled = s.WarningDisabled || parentSettings.WarningDisabled
	if len(s.Service) == 0 {
		s.Service = parentSettings.Service
	}
	if len(s.DatasourceUid) == 0 {
		s.DatasourceUid = parentSettings.DatasourceUid
	}
	if len(s.Ranges) == 0 {
		s.Ranges = parentSettings.Ranges
	}
	return s
}

func (g *GroupSettings) inheritGroupSettings(parentSettings GroupSettings) *GroupSettings {
	if !(g.Columns > 0) {
		g.Columns = parentSettings.Columns
	}
	//TODO: overwrite spacing > 0
	if !(g.Spacing > 0) {
		g.Spacing = parentSettings.Spacing
	}
	return g
}
