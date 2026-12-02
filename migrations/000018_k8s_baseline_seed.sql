-- +goose Up
-- 部署基线种子：与参照站 k8smanager（k8s_config fixtures）逐条对齐。
-- 24 个支持的操作系统 + 4 组 Kubernetes/kubeasz 版本映射及其兼容关系。
-- 幂等：按 (os_type, version) 与 kubernetes_version 唯一键去重，重复执行不产生副本。

INSERT INTO biz_k8s_supported_os (os_type, version, notes_url, is_active, sort_order, remark, created_at, updated_at) VALUES
 ('Ubuntu', '18.04', '', TRUE, 1, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Ubuntu', '20.04', '', TRUE, 2, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Ubuntu', '22.04', '', TRUE, 3, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Ubuntu', '24.04', '', TRUE, 4, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Rocky Linux', '8', '', TRUE, 101, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Rocky Linux', '9', '', TRUE, 102, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('CentOS', '7', '', TRUE, 150, 'CentOS 7 已 EOL，需目标机自带可用的 yum 源（如 vault.centos.org 或内网镜像）才能安装基础软件包。', '2026-09-11 16:42:36', '2026-09-17 09:35:07'),
 ('openEuler', '22.03 LTS', '', TRUE, 201, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('openEuler', '24.03 LTS', '', TRUE, 202, '官方文档标注该系统存在额外说明，部署前请核对 kubeasz 文档。', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Kylin Linux Advanced Server V10', '麒麟V10 Halberd', '', TRUE, 301, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Kylin Linux Advanced Server V10', '麒麟V10 Lance', '', TRUE, 302, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Kylin Linux Advanced Server V10', '麒麟V10 Tercel', '', TRUE, 303, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Debian', '12', '', TRUE, 401, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Debian', '13', '', TRUE, 402, '官方文档标注该系统存在额外说明，部署前请核对 kubeasz 文档。', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Fedora', '36', '', TRUE, 501, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Fedora', '37', '', TRUE, 502, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('RHEL', '8', '', TRUE, 601, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('RHEL', '9', '', TRUE, 602, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Alma Linux', '8', '', TRUE, 701, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Alma Linux', '9', '', TRUE, 702, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Anolis OS', '8.x ANCK', '', TRUE, 801, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Anolis OS', '8.x RHCK', '', TRUE, 802, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('openSUSE Leap', '15.x', '', TRUE, 901, '官方文档标注该系统存在额外说明，部署前请核对 kubeasz 文档。', '2026-09-11 16:42:36', '2026-09-11 16:42:36'),
 ('Alibaba Linux', '3.2104', '', TRUE, 1001, '', '2026-09-11 16:42:36', '2026-09-11 16:42:36')
ON CONFLICT (os_type, version) DO NOTHING;

INSERT INTO biz_k8s_version_mapping (kubernetes_version, kubeasz_version, is_active, sort_order, remark, created_at, updated_at) VALUES
 ('1.33', '3.6.7', TRUE, 1, '', '2026-10-08 14:52:39', '2026-10-08 14:52:39'),
 ('1.34', '3.6.8', TRUE, 2, '', '2026-10-08 14:52:42', '2026-10-08 14:52:42'),
 ('1.35', '3.6.10', TRUE, 3, '', '2026-10-08 14:52:45', '2026-10-08 14:52:45'),
 ('1.36', '3.7.0', TRUE, 4, '', '2026-10-08 14:52:49', '2026-10-08 14:52:49')
ON CONFLICT (kubernetes_version) DO NOTHING;

-- 1.33 / 1.34 / 1.35 兼容同一批系统：Ubuntu 20.04+、Rocky 8/9、Fedora 36/37、Alma 8/9、openSUSE 15.x。
INSERT INTO biz_k8s_version_supported_os (version_id, os_id)
SELECT v.id, o.id
FROM biz_k8s_version_mapping v
JOIN biz_k8s_supported_os o ON (o.os_type, o.version) IN (
    ('Ubuntu', '20.04'), ('Ubuntu', '22.04'), ('Ubuntu', '24.04'),
    ('Rocky Linux', '8'), ('Rocky Linux', '9'),
    ('Fedora', '36'), ('Fedora', '37'),
    ('Alma Linux', '8'), ('Alma Linux', '9'),
    ('openSUSE Leap', '15.x')
)
WHERE v.kubernetes_version IN ('1.33', '1.34', '1.35')
ON CONFLICT DO NOTHING;

-- 1.36 额外支持 openEuler 22.03/24.03 与 Debian 12/13。
INSERT INTO biz_k8s_version_supported_os (version_id, os_id)
SELECT v.id, o.id
FROM biz_k8s_version_mapping v
JOIN biz_k8s_supported_os o ON (o.os_type, o.version) IN (
    ('Ubuntu', '22.04'), ('Ubuntu', '24.04'),
    ('Rocky Linux', '8'), ('Rocky Linux', '9'),
    ('openEuler', '22.03 LTS'), ('openEuler', '24.03 LTS'),
    ('Debian', '12'), ('Debian', '13'),
    ('Fedora', '36'), ('Fedora', '37'),
    ('Alma Linux', '8'), ('Alma Linux', '9'),
    ('openSUSE Leap', '15.x')
)
WHERE v.kubernetes_version = '1.36'
ON CONFLICT DO NOTHING;

-- +goose Down
DELETE FROM biz_k8s_version_supported_os vo
USING biz_k8s_version_mapping v
WHERE vo.version_id = v.id AND v.kubernetes_version IN ('1.33', '1.34', '1.35', '1.36');
DELETE FROM biz_k8s_version_mapping WHERE kubernetes_version IN ('1.33', '1.34', '1.35', '1.36');
DELETE FROM biz_k8s_supported_os WHERE (os_type, version) IN (
    ('Ubuntu', '18.04'), ('Ubuntu', '20.04'), ('Ubuntu', '22.04'), ('Ubuntu', '24.04'),
    ('Rocky Linux', '8'), ('Rocky Linux', '9'), ('CentOS', '7'),
    ('openEuler', '22.03 LTS'), ('openEuler', '24.03 LTS'),
    ('Kylin Linux Advanced Server V10', '麒麟V10 Halberd'),
    ('Kylin Linux Advanced Server V10', '麒麟V10 Lance'),
    ('Kylin Linux Advanced Server V10', '麒麟V10 Tercel'),
    ('Debian', '12'), ('Debian', '13'), ('Fedora', '36'), ('Fedora', '37'),
    ('RHEL', '8'), ('RHEL', '9'), ('Alma Linux', '8'), ('Alma Linux', '9'),
    ('Anolis OS', '8.x ANCK'), ('Anolis OS', '8.x RHCK'),
    ('openSUSE Leap', '15.x'), ('Alibaba Linux', '3.2104')
);
