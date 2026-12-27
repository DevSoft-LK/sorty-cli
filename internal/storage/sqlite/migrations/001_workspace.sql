CREATE TABLE nodes (
 id INTEGER PRIMARY KEY AUTOINCREMENT,
 parent_id INTEGER REFERENCES nodes(id) ON DELETE RESTRICT,
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 kind TEXT NOT NULL CHECK(kind IN ('directory','file')),
 size INTEGER NOT NULL CHECK(size >= 0 AND (kind='file' OR size=0)),
 created_ns INTEGER NOT NULL,
 modified_ns INTEGER NOT NULL CHECK(modified_ns >= created_ns),
 CHECK((id=1 AND parent_id IS NULL AND kind='directory' AND name='/')
    OR (id>1 AND parent_id IS NOT NULL AND parent_id<>id AND name<>'/')),
 UNIQUE(parent_id,name_key)
);
CREATE TABLE file_contents (
 node_id INTEGER PRIMARY KEY REFERENCES nodes(id) ON DELETE CASCADE,
 content BLOB NOT NULL
);
