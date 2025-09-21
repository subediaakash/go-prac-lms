package models

type User struct {
	ID       uint     `gorm:"primaryKey"`
	Username string   `gorm:"unique;not null"`
	Email    string   `gorm:"unique;not null"`
	Password string   `gorm:"not null"`
	Role     UserRole `gorm:"not null"`
}

type UserRole int

const (
	ADMIN UserRole = iota
	STUDENT
	TEACHER
)

type Course struct {
	ID          uint   `gorm:"primaryKey"`
	Title       string `gorm:"not null"`
	Description string
	TeacherID   uint
	Teacher     User `gorm:"foreignKey:TeacherID" json:"-"`
}

type Enrollment struct {
	ID        uint `gorm:"primaryKey"`
	StudentID uint
	CourseID  uint
	Student   User   `gorm:"foreignKey:StudentID"`
	Course    Course `gorm:"foreignKey:CourseID"`
}

type Assignment struct {
	ID         uint   `gorm:"primaryKey"`
	Title      string `gorm:"not null"`
	ContentUrl string `gorm:"constraint:OnDelete:CASCADE;"`
	CourseID   uint
	Course     Course `gorm:"foreignKey:CourseID"`
	DueDate    string
}

type Submission struct {
	ID           uint `gorm:"primaryKey"`
	AssignmentID uint
	StudentID    uint
	ContentUrl   string
	Grade        *float64
	Assignment   Assignment `gorm:"foreignKey:AssignmentID"`
	Student      User       `gorm:"foreignKey:StudentID"`
}
