ALTER TABLE sys_schedule_request
  ADD INDEX idx_schedule_request_active (task_code, status, id),
  ADD INDEX idx_schedule_request_expire (status, created_at),
  ADD INDEX idx_schedule_request_finished (finished_at);
