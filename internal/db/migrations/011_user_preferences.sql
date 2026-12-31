-- Personal UI settings; empty means unset (the browser decides). They stay on
-- this node: peers do not receive them, and changing them leaves updated_at alone.
ALTER TABLE users ADD COLUMN theme TEXT NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN language TEXT NOT NULL DEFAULT '';
