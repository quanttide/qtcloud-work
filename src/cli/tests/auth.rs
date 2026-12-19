//! 场景：令牌保存在本地配置里——auth login 落配置、status 只报来源不露令牌、
//! 远端命令没有环境变量时也能从配置读到令牌。

mod common;

use common::Fixture;
use serde_json::Value as Json;

#[test]
fn auth登录查看与退出() {
    let fix = Fixture::new("auth");
    let status = fix.run(false, &["auth", "status", "--json"]);
    assert!(status.ok(), "{}", status.crop());
    let payload: Json = serde_json::from_str(status.stdout().trim()).expect("status JSON");
    assert_eq!(payload["data"]["tokenSource"], "none");
    assert_eq!(payload["data"]["tokenConfigured"], false);

    let login = fix.run(false, &["auth", "login", "secret-token"]);
    assert!(login.ok(), "{}", login.crop());
    assert!(
        !login.crop().contains("secret-token"),
        "不该把令牌印出来：{}",
        login.crop()
    );

    let status = fix.run(false, &["auth", "status", "--json"]);
    assert!(status.ok(), "{}", status.crop());
    let payload: Json = serde_json::from_str(status.stdout().trim()).expect("status JSON");
    assert_eq!(payload["data"]["tokenSource"], "config");
    assert_eq!(payload["data"]["tokenConfigured"], true);
    assert!(
        !status.crop().contains("secret-token"),
        "状态里也不该露出令牌：{}",
        status.crop()
    );

    let saved = common::read(&fix.xdg.join("config/qtcloud-work/config.yaml"));
    assert!(
        saved.contains("secret-token"),
        "配置里要真的存下令牌：{saved}"
    );
    #[cfg(unix)]
    {
        use std::os::unix::fs::PermissionsExt;
        let mode = std::fs::metadata(fix.xdg.join("config/qtcloud-work/config.yaml"))
            .expect("读配置权限")
            .permissions()
            .mode()
            & 0o777;
        assert_eq!(mode, 0o600, "配置文件权限应为 0600");
    }

    let logout = fix.run(false, &["auth", "logout"]);
    assert!(logout.ok(), "{}", logout.crop());
    let status = fix.run(false, &["auth", "status", "--json"]);
    assert!(status.ok(), "{}", status.crop());
    let payload: Json = serde_json::from_str(status.stdout().trim()).expect("status JSON");
    assert_eq!(payload["data"]["tokenSource"], "none");
}
