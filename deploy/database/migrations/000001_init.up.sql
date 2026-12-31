CREATE TABLE schools (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 name VARCHAR(100) NOT NULL, code VARCHAR(64) NOT NULL, address VARCHAR(255) NOT NULL DEFAULT '',
 created_at DATETIME(6) NOT NULL, updated_at DATETIME(6) NOT NULL,
 UNIQUE KEY uq_school_code(code), KEY idx_school_time(created_at,id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE TABLE classes (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 school_id BIGINT UNSIGNED NOT NULL, grade VARCHAR(32) NOT NULL, name VARCHAR(100) NOT NULL, code VARCHAR(64) NOT NULL,
 created_at DATETIME(6) NOT NULL, updated_at DATETIME(6) NOT NULL,
 UNIQUE KEY uq_class_code(school_id,code), UNIQUE KEY uq_class_school(id,school_id),
 KEY idx_class_school_grade(school_id,grade,created_at,id), KEY idx_class_grade(grade,created_at,id), KEY idx_class_time(created_at,id),
 CONSTRAINT fk_class_school FOREIGN KEY(school_id) REFERENCES schools(id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
CREATE TABLE students (
 id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT PRIMARY KEY,
 school_id BIGINT UNSIGNED NOT NULL, class_id BIGINT UNSIGNED NOT NULL,
 name VARCHAR(100) NOT NULL, student_no VARCHAR(64) NOT NULL,
 created_at DATETIME(6) NOT NULL, updated_at DATETIME(6) NOT NULL,
 UNIQUE KEY uq_student_no(school_id,student_no), KEY idx_student_class_school(class_id,school_id),
 KEY idx_student_school(school_id,created_at,id), KEY idx_student_class(class_id,created_at,id),
 KEY idx_student_no(student_no,created_at,id), KEY idx_student_time(created_at,id),
 CONSTRAINT fk_student_class FOREIGN KEY(class_id,school_id) REFERENCES classes(id,school_id) ON DELETE RESTRICT ON UPDATE RESTRICT
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_0900_bin;
