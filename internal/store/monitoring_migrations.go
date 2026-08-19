package store

func init() {
	migrations = append(migrations, migration{version: 3, statements: []string{
		`CREATE TABLE IF NOT EXISTS corridor_sensors(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,corridor_id TEXT NOT NULL,segment_id TEXT NOT NULL,code TEXT NOT NULL,kind TEXT NOT NULL,unit TEXT NOT NULL,warning_threshold REAL NOT NULL,critical_threshold REAL NOT NULL,status TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,UNIQUE(tenant_id,code),FOREIGN KEY(corridor_id) REFERENCES corridors(id),FOREIGN KEY(segment_id) REFERENCES segments(id))`,
		`CREATE INDEX IF NOT EXISTS idx_corridor_sensors_scope ON corridor_sensors(tenant_id,corridor_id,segment_id,status)`,
		`CREATE TABLE IF NOT EXISTS sensor_readings(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,sensor_id TEXT NOT NULL,value REAL NOT NULL,severity TEXT NOT NULL,observed_at TEXT NOT NULL,received_at TEXT NOT NULL,UNIQUE(sensor_id,observed_at),FOREIGN KEY(sensor_id) REFERENCES corridor_sensors(id))`,
		`CREATE INDEX IF NOT EXISTS idx_sensor_readings_timeline ON sensor_readings(tenant_id,sensor_id,observed_at DESC)`,
		`CREATE TABLE IF NOT EXISTS incident_alarms(id TEXT PRIMARY KEY,tenant_id TEXT NOT NULL,reading_id TEXT NOT NULL,sensor_id TEXT NOT NULL,severity TEXT NOT NULL,status TEXT NOT NULL,attempts INTEGER NOT NULL,available_at TEXT NOT NULL,last_error TEXT NOT NULL,version INTEGER NOT NULL,created_at TEXT NOT NULL,updated_at TEXT NOT NULL,UNIQUE(reading_id),FOREIGN KEY(reading_id) REFERENCES sensor_readings(id),FOREIGN KEY(sensor_id) REFERENCES corridor_sensors(id))`,
		`CREATE INDEX IF NOT EXISTS idx_incident_alarms_queue ON incident_alarms(status,available_at,severity,created_at)`,
		`CREATE TABLE IF NOT EXISTS monitoring_audit(id INTEGER PRIMARY KEY AUTOINCREMENT,tenant_id TEXT NOT NULL,request_id TEXT NOT NULL,action TEXT NOT NULL,object_id TEXT NOT NULL,outcome TEXT NOT NULL,created_at TEXT NOT NULL,UNIQUE(tenant_id,request_id,action))`,
	}})
}
