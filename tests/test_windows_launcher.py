from __future__ import annotations

import importlib
import sys
import types
import unittest
from pathlib import Path
from unittest import mock


def _load_launcher() -> types.ModuleType:
    """Import windows_launcher on any OS without a Tk installation."""
    if "windows_launcher" in sys.modules:
        return sys.modules["windows_launcher"]
    tk = types.ModuleType("tkinter")
    for name in ("messagebox", "scrolledtext", "ttk"):
        sub = types.ModuleType(f"tkinter.{name}")
        setattr(tk, name, sub)
        sys.modules[f"tkinter.{name}"] = sub
    sys.modules.setdefault("tkinter", tk)
    return importlib.import_module("windows_launcher")


class ComposeTests(unittest.TestCase):
    def test_compose_binds_port_to_loopback(self) -> None:
        launcher = _load_launcher()
        self.assertIn('"127.0.0.1:8080:8080"', launcher.COMPOSE)

    def test_compose_keeps_data_in_named_volume(self) -> None:
        launcher = _load_launcher()
        self.assertIn("twitch_kick_miner_data:/data", launcher.COMPOSE)
        self.assertIn("GRUB_DB_PATH: /data/miner.db", launcher.COMPOSE)

    def test_compose_has_no_secrets(self) -> None:
        launcher = _load_launcher()
        self.assertNotIn("GRUB_MASTER_KEY:", launcher.COMPOSE)
        self.assertNotIn("AGE-SECRET-KEY", launcher.COMPOSE)

    def test_app_url_points_at_discover(self) -> None:
        launcher = _load_launcher()
        self.assertEqual(launcher.APP_URL, "http://127.0.0.1:8080/discover")


class ExecutableDiscoveryTests(unittest.TestCase):
    def test_docker_executable_prefers_path(self) -> None:
        launcher = _load_launcher()
        with mock.patch.object(launcher.shutil, "which", return_value="/usr/bin/docker"):
            self.assertEqual(launcher.docker_executable(), "/usr/bin/docker")

    def test_docker_executable_returns_none_when_missing(self) -> None:
        launcher = _load_launcher()
        with mock.patch.object(launcher.shutil, "which", return_value=None), mock.patch.object(
            Path, "exists", return_value=False
        ):
            self.assertIsNone(launcher.docker_executable())

    def test_docker_desktop_executable_found(self) -> None:
        launcher = _load_launcher()
        desktop = r"C:\Program Files\Docker\Docker\Docker Desktop.exe"
        with mock.patch.object(
            Path, "exists", autospec=True, side_effect=lambda path: str(path) == desktop
        ):
            self.assertEqual(launcher.docker_desktop_executable(), desktop)

    def test_docker_desktop_executable_missing(self) -> None:
        launcher = _load_launcher()
        with mock.patch.object(Path, "exists", return_value=False):
            self.assertIsNone(launcher.docker_desktop_executable())


if __name__ == "__main__":
    unittest.main()
