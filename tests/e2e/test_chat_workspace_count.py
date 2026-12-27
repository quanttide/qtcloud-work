"""E2E-CHAT-001：人类通过 chat 提问默认工作空间的文档数，chat 正确回答。"""

from __future__ import annotations

import pytest

from support.stack import (
    count_documents,
    create_workspace,
    get_messages,
    run_chat,
    seed_documents,
)

QUESTION = "创始人租户的默认工作空间有几个文档？"
TARGET = "founder-default"
TARGET_TITLE = "创始人租户的默认工作空间"
DECOY = "other-default"
DECOY_TITLE = "其他默认工作空间"

DOCUMENTS = {
    "报告": ["周报.md", "月报.md", "复盘.md"],
    "会议": ["周会.md", "评审.md"],
    "规范": ["命名.md", "流程.md"],
}
DECOY_DOCUMENTS = {"报告": ["干扰一.md", "干扰二.md"]}


def _seed(stack, count: int) -> dict[str, list[str]]:
    create_workspace(stack, TARGET, TARGET_TITLE)
    create_workspace(stack, DECOY, DECOY_TITLE)
    seed_documents(stack, TARGET, DOCUMENTS, limit=count)
    seed_documents(stack, DECOY, DECOY_DOCUMENTS)

    per_category, total = count_documents(stack, TARGET)
    assert total == count, per_category
    assert count_documents(stack, DECOY)[1] == 2
    return per_category


@pytest.mark.parametrize("count", [7, 5, 0])
def test_chat_reports_workspace_document_count(stack, count: int) -> None:
    per_category = _seed(stack, count)
    if count == 7:
        assert sorted(per_category) == sorted(DOCUMENTS)

    process, payload = run_chat(stack, QUESTION, TARGET)
    assert process.returncode == 0, process.stderr
    assert payload is not None, process.stdout
    assert payload["ok"] is True, payload

    reply = payload["data"]["reply"]
    conversation = payload["data"]["conversation"]
    assert conversation
    assert f"{count} 个文档" in reply
    assert "文档" in reply
    if count == 7:
        assert "2 个文档" not in reply
        assert "3 个文档" not in reply

    messages = get_messages(stack, conversation)
    assert [message["role"] for message in messages] == ["user", "assistant"]
    assert messages[0]["content"] == QUESTION
    assert messages[0].get("workspace") == TARGET
    assert f"{count} 个文档" in messages[1]["content"]

    recorded = stack.fake_pi.messages
    assert len(recorded) == 1
    injected = recorded[0]
    assert "[工作区资料]" in injected
    assert TARGET_TITLE in injected
    assert injected.count("- workspaces/") == count
    assert QUESTION in injected
    assert DECOY not in injected

    agents = stack.fake_pi.agent_ids()
    assert len(agents) == 1
    files = stack.fake_pi.files(agents[0])
    target_files = [path for path in files if path.startswith(f"workspaces/{TARGET}/")]
    assert len(target_files) == count
    assert all(DECOY not in path for path in files)


def test_chat_without_workspace_does_not_guess(stack) -> None:
    _seed(stack, 7)

    process, payload = run_chat(stack, QUESTION, None)
    assert process.returncode == 0, process.stderr
    assert payload is not None, process.stdout
    assert payload["ok"] is True, payload

    reply = payload["data"]["reply"]
    conversation = payload["data"]["conversation"]
    assert "没有提供工作区上下文" in reply
    assert "7 个文档" not in reply

    messages = get_messages(stack, conversation)
    assert [message["role"] for message in messages] == ["user", "assistant"]
    assert messages[0]["content"] == QUESTION
    assert "workspace" not in messages[0]

    recorded = stack.fake_pi.messages
    assert len(recorded) == 1
    assert "[工作区资料]" not in recorded[0]
