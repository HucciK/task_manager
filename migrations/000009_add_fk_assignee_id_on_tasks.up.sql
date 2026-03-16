ALTER TABLE tasks
ADD CONSTRAINT fk_tasks_assignee_id
FOREIGN KEY (assignee_id) REFERENCES users(id);