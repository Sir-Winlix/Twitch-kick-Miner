from __future__ import annotations

import os
import shutil
import subprocess
import sys
import threading
import time
import webbrowser
from pathlib import Path
import tkinter as tk
from tkinter import messagebox, scrolledtext, ttk


APP_NAME = "Twitch & Kick Miner"
APP_URL = "http://127.0.0.1:8080/discover"
PROJECT_DIR = Path(os.getenv("LOCALAPPDATA", Path.home())) / APP_NAME
COMPOSE_FILE = PROJECT_DIR / "compose.yml"


COMPOSE = """name: twitch-kick-miner

services:
  data-init:
    image: alpine:3.21
    container_name: twitch-kick-miner-data-init
    user: "0:0"
    volumes:
      - twitch_kick_miner_data:/data
    command: chown -R 65532:65532 /data
    restart: "no"

  miner:
    image: ghcr.io/sir-winlix/twitch-kick-miner:latest
    container_name: twitch-kick-miner
    user: "0:0"
    restart: unless-stopped
    depends_on:
      data-init:
        condition: service_completed_successfully
    ports:
      - "127.0.0.1:8080:8080"
    environment:
      GRUB_DB_PATH: /data/miner.db
      GRUB_HTTP_ADDR: 0.0.0.0:8080
      GRUB_SECURE_COOKIES: "0"
      TZ: "Europe/Madrid"
      GRUB_KICK_SIDECAR_TEMPLATE: "twitch-kick-miner-browser-{slug}"
      GRUB_KICK_SIDECAR_PORT: "9090"
    volumes:
      - twitch_kick_miner_data:/data
      - /var/run/docker.sock:/var/run/docker.sock

  watchtower:
    image: containrrr/watchtower:latest
    container_name: twitch-kick-miner-watchtower
    restart: unless-stopped
    environment:
      DOCKER_API_VERSION: "1.44"
    volumes:
      - /var/run/docker.sock:/var/run/docker.sock
    command: --interval 21600 --cleanup twitch-kick-miner

volumes:
  twitch_kick_miner_data:
"""


def docker_executable() -> str | None:
    for candidate in (
        shutil.which("docker"),
        r"C:\Program Files\Docker\Docker\resources\bin\docker.exe",
    ):
        if candidate and Path(candidate).exists():
            return candidate
    return None


def docker_desktop_executable() -> str | None:
    candidates = (
        r"C:\Program Files\Docker\Docker\Docker Desktop.exe",
        r"C:\Program Files\Docker\Docker\frontend\Docker Desktop.exe",
    )
    for candidate in candidates:
        if Path(candidate).exists():
            return candidate
    return None


def shell_escape_runas(arguments: str) -> bool:
    import ctypes
    from ctypes import wintypes

    shell32 = ctypes.WinDLL("shell32", use_last_error=True)
    shell32.ShellExecuteW.argtypes = (
        wintypes.HWND,
        wintypes.LPCWSTR,
        wintypes.LPCWSTR,
        wintypes.LPCWSTR,
        wintypes.LPCWSTR,
        ctypes.c_int,
    )
    result = shell32.ShellExecuteW(
        None,
        "runas",
        "winget.exe",
        arguments,
        None,
        1,
    )
    return result > 32


class Launcher:
    def __init__(self) -> None:
        self.root = tk.Tk()
        self.root.title(APP_NAME)
        self.root.geometry("620x390")
        self.root.minsize(520, 320)
        self.root.configure(padx=12, pady=12)

        ttk.Label(
            self.root,
            text=APP_NAME,
            font=("Segoe UI", 16, "bold"),
        ).pack(anchor="w")
        self.status = tk.StringVar(value="Preparado")
        ttk.Label(self.root, textvariable=self.status).pack(anchor="w", pady=(4, 8))

        button_row = ttk.Frame(self.root)
        button_row.pack(fill="x")
        self.open_button = ttk.Button(button_row, text="Abrir aplicación", command=self.open_app)
        self.open_button.pack(side="left")
        ttk.Button(button_row, text="Actualizar y reiniciar", command=self.start_auto).pack(
            side="left", padx=(8, 0)
        )
        ttk.Button(button_row, text="Detener", command=self.stop_services).pack(
            side="left", padx=(8, 0)
        )

        self.log = scrolledtext.ScrolledText(
            self.root,
            height=14,
            state="disabled",
            wrap="word",
        )
        self.log.pack(fill="both", expand=True, pady=(10, 0))

        PROJECT_DIR.mkdir(parents=True, exist_ok=True)
        COMPOSE_FILE.write_text(COMPOSE, encoding="utf-8")
        self.root.protocol("WM_DELETE_WINDOW", self.root.destroy)
        self.root.after(500, self.start_auto)

    def write(self, text: str) -> None:
        self.root.after(
            0,
            lambda: (
                self.log.configure(state="normal"),
                self.log.insert("end", text + "\n"),
                self.log.see("end"),
                self.log.configure(state="disabled"),
            ),
        )

    def set_status(self, text: str) -> None:
        self.root.after(0, lambda: self.status.set(text))

    def run(self, arguments: list[str], timeout: int = 120) -> subprocess.CompletedProcess[str]:
        return subprocess.run(
            arguments,
            cwd=str(PROJECT_DIR),
            capture_output=True,
            text=True,
            timeout=timeout,
            check=False,
        )

    def open_app(self) -> None:
        webbrowser.open(APP_URL)

    def start_auto(self) -> None:
        threading.Thread(target=self._start_auto, daemon=True).start()

    def _start_auto(self) -> None:
        self.set_status("Comprobando Docker...")
        docker = docker_executable()

        if docker is None:
            self.write("Docker no está instalado.")
            self.write("Abriendo la instalación automática de Docker Desktop...")
            if not shell_escape_runas(
                "install --exact --id Docker.DockerDesktop "
                "--accept-package-agreements --accept-source-agreements --silent"
            ):
                self.set_status("No se pudo iniciar la instalación")
                messagebox.showerror(
                    APP_NAME,
                    "No se pudo iniciar la instalación de Docker Desktop.",
                )
                return
            self.set_status("Instalando Docker Desktop...")
            self.write("Completa la instalación de Docker Desktop.")
            self.write("Cuando termine, abre este programa de nuevo.")
            return

        desktop = docker_desktop_executable()
        if desktop:
            engine = self.run([docker, "info"], timeout=15)
            if engine.returncode != 0:
                self.write("Iniciando Docker Desktop...")
                subprocess.Popen([desktop], stdout=subprocess.DEVNULL, stderr=subprocess.DEVNULL)

        deadline = time.monotonic() + 300
        while time.monotonic() < deadline:
            result = self.run([docker, "info"], timeout=15)
            if result.returncode == 0:
                break
            self.set_status("Esperando Docker Desktop...")
            time.sleep(3)
        else:
            self.set_status("Docker no respondió")
            self.write("Docker Desktop no pudo arrancar en 5 minutos.")
            messagebox.showerror(
                APP_NAME,
                "Docker Desktop no respondió. Reinicia Windows y abre de nuevo el programa.",
            )
            return

        self.set_status("Descargando o actualizando...")
        self.write("Descargando la última versión de Twitch/Kick Miner...")
        pull = self.run(
            [docker, "compose", "-f", str(COMPOSE_FILE), "pull"],
            timeout=600,
        )
        if pull.returncode != 0:
            self.write(pull.stdout)
            self.write(pull.stderr)
            self.set_status("Error al descargar la imagen")
            messagebox.showerror(
                APP_NAME,
                "No se pudo descargar la imagen del minero.\n\n"
                + (pull.stderr or pull.stdout),
            )
            return

        self.set_status("Iniciando servicios...")
        up = self.run(
            [docker, "compose", "-f", str(COMPOSE_FILE), "up", "-d", "--remove-orphans"],
            timeout=600,
        )
        self.write(up.stdout)
        self.write(up.stderr)
        if up.returncode != 0:
            self.set_status("Error al iniciar")
            messagebox.showerror(
                APP_NAME,
                "No se pudo iniciar el minero.\n\n" + (up.stderr or up.stdout),
            )
            return

        deadline = time.monotonic() + 60
        while time.monotonic() < deadline:
            try:
                import urllib.request

                with urllib.request.urlopen(APP_URL, timeout=2) as response:
                    if response.status < 500:
                        break
            except Exception:
                pass
            time.sleep(1)

        self.set_status("Ejecutándose")
        self.write("Aplicación disponible en " + APP_URL)
        self.open_app()

    def stop_services(self) -> None:
        threading.Thread(target=self._stop_services, daemon=True).start()

    def _stop_services(self) -> None:
        docker = docker_executable()
        if docker is None:
            self.set_status("Docker no disponible")
            return
        self.set_status("Deteniendo servicios...")
        result = self.run(
            [docker, "compose", "-f", str(COMPOSE_FILE), "down"],
            timeout=120,
        )
        self.write(result.stdout)
        self.write(result.stderr)
        self.set_status("Detenido")

    def run_app(self) -> None:
        self.root.mainloop()


if __name__ == "__main__":
    Launcher().run_app()
