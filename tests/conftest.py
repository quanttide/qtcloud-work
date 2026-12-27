"""端到端测试的共用夹具：构建 provider 与 CLI，每个用例起一套隔离栈。"""

from __future__ import annotations

import subprocess
from pathlib import Path

import pytest

from support.fake_pi import FakePi
from support.stack import TEST_TOKEN, Stack, start_provider, stop_provider

REPO_ROOT = Path(__file__).resolve().parents[1]


@pytest.fixture(scope="session")
def provider_bin(tmp_path_factory) -> Path:
    output = tmp_path_factory.mktemp("provider-bin") / "qtcloud-work-provider"
    subprocess.run(
        ["go", "build", "-o", str(output), "./cmd/server"],
        cwd=REPO_ROOT / "src" / "provider",
        check=True,
    )
    return output


@pytest.fixture(scope="session")
def cli_bin() -> Path:
    cargo_dir = REPO_ROOT / "src" / "cli"
    subprocess.run(
        ["cargo", "build", "--bin", "qtcloud-work"],
        cwd=cargo_dir,
        check=True,
    )
    binary = cargo_dir / "target" / "debug" / "qtcloud-work"
    assert binary.is_file(), binary
    return binary


@pytest.fixture
def stack(provider_bin: Path, cli_bin: Path, tmp_path: Path) -> Stack:
    fake_pi = FakePi().start()
    try:
        store = tmp_path / "store"
        store.mkdir()
        xdg = tmp_path / "xdg"
        (xdg / "data").mkdir(parents=True)
        (xdg / "config").mkdir()

        provider = start_provider(provider_bin, fake_pi, store, tmp_path / "provider.log")
        try:
            yield Stack(
                base_url=provider.base_url,
                token=TEST_TOKEN,
                store=store,
                xdg=xdg,
                cli_bin=cli_bin,
                fake_pi=fake_pi,
                log_path=provider.log_path,
            )
        finally:
            stop_provider(provider)
    finally:
        fake_pi.stop()
