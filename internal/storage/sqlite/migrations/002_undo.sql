CREATE TABLE last_sort (
 id INTEGER PRIMARY KEY CHECK(id=1),
 source_id INTEGER NOT NULL,
 source_path TEXT NOT NULL,
 sorted_ns INTEGER NOT NULL,
 undone_ns INTEGER
);

-- IDs are historical. Created folders can disappear during undo.
CREATE TABLE last_sort_files (
 file_id INTEGER PRIMARY KEY,
 name TEXT NOT NULL,
 folder_id INTEGER NOT NULL,
 folder_name TEXT NOT NULL,
 created_folder INTEGER NOT NULL CHECK(created_folder IN (0,1)),
 modified_ns INTEGER NOT NULL
);
