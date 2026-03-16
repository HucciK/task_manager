ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_creator_id
FOREIGN KEY (creator_id) REFERENCES users(id);