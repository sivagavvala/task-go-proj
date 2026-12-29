package models

// ---------------------------------------------------------
// This is the GORM model — it maps to a database TABLE.
//
// GORM reads the struct fields and:
//   - Creates a table called "tasks" (plural of Task)
//   - Each field becomes a column
//   - Tags like `gorm:"primaryKey"` add constraints
//
// This is NOT the same as the protobuf Task message.
// Proto = what travels over the network.
// Model = what lives in the database.
// You convert between them in the handler.
// ---------------------------------------------------------

type Task struct {
	ID          uint32 `gorm:"primaryKey;autoIncrement"`
	Title       string `gorm:"not null"`
	Description string
	Status      string `gorm:"default:todo"` // "todo", "in_progress", "done"
	CreatedBy   uint32 `gorm:"not null"`
}
