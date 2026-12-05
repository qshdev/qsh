<table>
  <tr>
    <td width="80%" valign="middle">
      <h1>Quercus Shell -- QSH</h1>
    </td>
    <td width="20%" align="center" valign="middle">
      <img src="docs/media/logo.png" width="100" alt="QSH Logo">
    </td>
  </tr>
</table>

### Welcome!

Hello everyone!, welcome to *Quercus*, my command-line for Linux, MacOs & Android(*Termux*), made simple, for simple users, enjoy the UX!

## Install

Remember you can download the bin from qsh/bin/OS/ARCH/qsh if your device is compatible.

```bash
git clone https://github.com/qshdev/qsh
cd qsh
./install.sh
```
OR manually:

```bash
git clone https://github.com/qshdev/qsh
cd qsh
mkdir -p "$HOME/.config/qsh" && mkdir -p "$HOME/.local/bin/"
cp Source/quercus.json "$HOME/.config/qsh/quercus.json"
cd bin && cd OS && cd ARCH # Replace OS to your OS and ARCH to your architecture. 
cp qsh "$HOME/.local/bin/qsh"
qsh
```
### Requirements

- Linux / MacOs / Android(Termux)
- Supported package managers:
  - apt
  - dnf
  - pacman
  - brew

## info

*Quercus* give you a friendly, and basic experience, Quercus is perfect if you are a begginer in this world of terminals.
Type *help* to see the available *built-in* commands in Quercus, but also you can type system commands.
