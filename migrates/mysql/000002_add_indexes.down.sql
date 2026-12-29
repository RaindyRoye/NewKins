-- Remove indexes added in migration 000002

DROP INDEX idx_pipeline_version_pipeline_id ON t_pipeline_version;
DROP INDEX idx_pipeline_version_number ON t_pipeline_version;
DROP INDEX idx_build_pipeline_id ON t_build;
DROP INDEX idx_build_status ON t_build;
DROP INDEX idx_build_created ON t_build;
DROP INDEX idx_org_pipe_org_id ON t_org_pipe;
DROP INDEX idx_org_pipe_pipe_id ON t_org_pipe;
DROP INDEX idx_user_org_org_id ON t_user_org;
DROP INDEX idx_artifact_package_repo_id ON t_artifact_package;
DROP INDEX idx_artifact_version_package_id ON t_artifact_version;
