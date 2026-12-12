# picker.ps1 - the graphics menu launch.exe shows before starting the title.
#
# A game-style options panel: dark, one row per setting, the value cycled with
# the arrows on the row or with Left/Right, Enter to launch, Esc to cancel.
# Every row is drawn in the form's Paint handler rather than with controls,
# so the look stays uniform and the code stays one file.
#
# Written for Windows PowerShell 5.1 and .NET Framework only. It writes its
# answer to stdout as `key=value` lines and exits 0; cancelling or closing the
# window exits 1 with nothing on stdout, which launch.exe reads as "do not
# start".
#
# Keep this file saved as UTF-8 WITH BOM: PowerShell 5.1 reads a script
# without one as ANSI, which breaks any non-ASCII label added later.
param(
    [string]$Preset = "medium",
    [string]$Vrs = "off",
    [string]$Fg = "on",
    [string]$Display = "fullscreen",
    [string]$AutoScale = "60"
)

$ErrorActionPreference = "Stop"
try {
    Add-Type -AssemblyName System.Windows.Forms
    Add-Type -AssemblyName System.Drawing
} catch {
    exit 1
}

# --- palette ---------------------------------------------------------------
$bg       = [System.Drawing.Color]::FromArgb(14, 14, 18)
$rowBg    = [System.Drawing.Color]::FromArgb(23, 23, 29)
$rowSel   = [System.Drawing.Color]::FromArgb(34, 34, 43)
$accent   = [System.Drawing.Color]::FromArgb(240, 180, 41)
$ink      = [System.Drawing.Color]::FromArgb(237, 237, 242)
$dim      = [System.Drawing.Color]::FromArgb(124, 124, 136)
$rule     = [System.Drawing.Color]::FromArgb(48, 48, 58)

# --- the rows --------------------------------------------------------------
# `Values` is cycled in order; `Idx` starts from what launcher.ini already
# holds, so the panel opens on the last run's state.
$rows = @(
    @{
        Key    = "preset"
        Name   = "QUALITY PRESET"
        Values = @("LOW", "MEDIUM", "HIGH", "ULTRA")
        Idx    = 1
        Notes  = @(
            "30 fps cap - DLSS performance - VRS off - 2 of the 4 ray-tracing keys off. For an 8 GB card.",
            "60 fps cap - DLSS balanced - VRS 1x2 - all 4 ray-tracing keys on.",
            "60 fps cap - DLSS quality - VRS 1x2 - all 4 ray-tracing keys on.",
            "60 fps cap - DLSS quality - VRS off - every quality key at ultra."
        )
    },
    @{
        Key    = "vrs"
        Name   = "VARIABLE RATE SHADING"
        Values = @("OFF", "1x2", "2x1", "2x2", "4x4")
        Idx    = 1
        Notes  = @(
            "Every pixel is shaded. What the layer did before this switch existed.",
            "One shading result per two pixels. A quarter less fragment work - but NOT compatible with DLSS or frame generation: their reconstruction reads per-pixel input, and a coarser rate turns the image into horizontal bands. Only use this with the upscaler and frame generation both off.",
            "One shading result per two pixels, the other axis. Same incompatibility as 1x2.",
            "One shading result per four pixels. Half the fragment work, visibly softer. Same incompatibility as 1x2.",
            "One shading result per sixteen pixels. Three quarters less work, much softer. Same incompatibility as 1x2."
        )
    },
    @{
        Key    = "fg"
        Name   = "FRAME GENERATION"
        Values = @("OFF", "ON")
        Idx    = 1
        Notes  = @(
            "The title's own frames only.",
            "DLSS generates frames between the title's own, roughly doubling the displayed rate and adding no GPU work. Needs a panel and a driver that accept them; if the image tears or flickers, this is the first switch to turn off."
        )
    },
    @{
        Key    = "guard"
        Name   = "BACK UP SETTINGS.INI"
        Values = @("OFF", "ON")
        Idx    = 1
        Notes  = @(
            "The preset rewrites settings.ini in place.",
            "Copy settings.ini to settings.ini.bak before the preset rewrites it, so a wrong step can be undone by copying it back."
        )
    },
    @{
        Key    = "display"
        Name   = "DISPLAY MODE"
        Values = @("WINDOWED", "FULLSCREEN")
        Idx    = 1
        Notes  = @(
            "A window with its frame, at the resolution the preset renders.",
            "Borderless full screen over the whole monitor. Alt+Enter switches back and forth while playing."
        )
    },
    @{
        Key    = "autoscale"
        Name   = "AUTO RESOLUTION"
        Values = @("OFF", "30", "60", "90", "120")
        Idx    = 2
        Notes  = @(
            "Render at the size the preset picked and stay there.",
            "Step the render scale down when the title's own frames run slower than 30 per second, back up when there is room. The reason it exists: frame generation reads the title's frames, and below 28 per second it has nothing to work with - generated frames come out as blocks.",
            "The same, held at 60. On a card that cannot carry 60 at the preset's scale the picture gets softer instead of the rate falling.",
            "Held at 90, for a high refresh panel.",
            "Held at 120, for a 120 Hz panel and a card that can carry it."
        )
    }
)

function Set-Index($row, $value) {
    $i = $row.Values.IndexOf($value.ToUpper())
    if ($i -ge 0) { $row.Idx = $i }
}
Set-Index $rows[0] $Preset
Set-Index $rows[1] $Vrs
Set-Index $rows[2] $Fg
Set-Index $rows[3] "on"
Set-Index $rows[4] $Display
Set-Index $rows[5] $AutoScale

$sel = 0

# --- form ------------------------------------------------------------------
$form = New-Object System.Windows.Forms.Form
$form.Text = "larp-NVIDIA"
$form.ClientSize = New-Object System.Drawing.Size(780, 560)
$form.StartPosition = "CenterScreen"
$form.FormBorderStyle = [System.Windows.Forms.FormBorderStyle]::FixedDialog
$form.MaximizeBox = $false
$form.MinimizeBox = $false
$form.BackColor = $bg
$form.ForeColor = $ink
$form.KeyPreview = $true

$fTitle  = New-Object System.Drawing.Font("Segoe UI Semibold", 26, [System.Drawing.FontStyle]::Bold)
$fSub    = New-Object System.Drawing.Font("Segoe UI", 9)
$fRow    = New-Object System.Drawing.Font("Segoe UI Semibold", 11)
$fValue  = New-Object System.Drawing.Font("Segoe UI Semibold", 13, [System.Drawing.FontStyle]::Bold)
$fArrow  = New-Object System.Drawing.Font("Segoe UI", 15, [System.Drawing.FontStyle]::Bold)
$fNote   = New-Object System.Drawing.Font("Segoe UI", 9)
$fBtn    = New-Object System.Drawing.Font("Segoe UI Semibold", 11, [System.Drawing.FontStyle]::Bold)

$rowTop = 112
$rowH = 47
$ruleY = $rowTop + ($rowH * $rows.Count) + 4
$noteY = $ruleY + 20
$btnY = 480

$launchRect = New-Object System.Drawing.Rectangle(430, $btnY, 310, 46)
$cancelRect = New-Object System.Drawing.Rectangle(300, $btnY, 110, 46)

$form.Add_Paint({
    $g = $args[1].Graphics
    $g.SmoothingMode = [System.Drawing.Drawing2D.SmoothingMode]::AntiAlias
    $g.TextRenderingHint = [System.Drawing.Text.TextRenderingHint]::ClearTypeGridFit
    $g.Clear($bg)

    # Header
    $g.DrawString("GRAPHICS", $fTitle, (New-Object System.Drawing.SolidBrush($ink)), 38, 22)
    $g.DrawString("larp-NVIDIA - Xbox Series S compatibility layer", $fSub, (New-Object System.Drawing.SolidBrush($dim)), 42, 74)

    $pen = New-Object System.Drawing.Pen($rule, 1)
    $g.DrawLine($pen, 40, 100, 740, 100)

    # Rows
    for ($i = 0; $i -lt $rows.Count; $i++) {
        $r = $rows[$i]
        $y = $rowTop + ($rowH * $i)
        $isSel = ($i -eq $sel)

        $fill = if ($isSel) { $rowSel } else { $rowBg }
        $g.FillRectangle((New-Object System.Drawing.SolidBrush($fill)), 40, $y, 700, ($rowH - 6))
        if ($isSel) {
            $g.FillRectangle((New-Object System.Drawing.SolidBrush($accent)), 40, $y, 4, ($rowH - 6))
        }

        $nameBrush = if ($isSel) { New-Object System.Drawing.SolidBrush($ink) } else { New-Object System.Drawing.SolidBrush($dim) }
        $g.DrawString($r.Name, $fRow, $nameBrush, 60, ($y + 16))

        $value = $r.Values[$r.Idx]
        $valBrush = if ($isSel) { New-Object System.Drawing.SolidBrush($accent) } else { New-Object System.Drawing.SolidBrush($ink) }
        $sz = $g.MeasureString($value, $fValue)
        $g.DrawString($value, $fValue, $valBrush, (700 - $sz.Width), ($y + 12))

        $arrowBrush = if ($isSel) { New-Object System.Drawing.SolidBrush($accent) } else { New-Object System.Drawing.SolidBrush($rule) }
        $g.DrawString("<", $fArrow, $arrowBrush, (700 - $sz.Width - 34), ($y + 9))
        $g.DrawString(">", $fArrow, $arrowBrush, 710, ($y + 9))
    }

    $g.DrawLine($pen, 40, $ruleY, 740, $ruleY)

    # Note for the selected row
    $note = $rows[$sel].Notes[$rows[$sel].Idx]
    $noteRect = New-Object System.Drawing.RectangleF(40, $noteY, 700, 84)
    $g.DrawString($note, $fNote, (New-Object System.Drawing.SolidBrush($dim)), $noteRect)

    # Buttons
    $g.FillRectangle((New-Object System.Drawing.SolidBrush($accent)), $launchRect)
    $launchText = "LAUNCH GAME"
    $lsz = $g.MeasureString($launchText, $fBtn)
    $g.DrawString($launchText, $fBtn, (New-Object System.Drawing.SolidBrush($bg)),
        ($launchRect.X + ($launchRect.Width - $lsz.Width) / 2), ($launchRect.Y + 13))

    $g.DrawRectangle((New-Object System.Drawing.Pen($rule, 1)), $cancelRect)
    $g.DrawString("CANCEL", $fBtn, (New-Object System.Drawing.SolidBrush($dim)), ($cancelRect.X + 22), ($cancelRect.Y + 13))

    $g.DrawString("Up/Down select   Left/Right change   Enter launch   Esc cancel",
        $fNote, (New-Object System.Drawing.SolidBrush($rule)), 40, 534)
})

$form.Add_MouseClick({
    $e = $args[1]
    $x = $e.X
    $y = $e.Y

    if ($launchRect.Contains($x, $y)) { $form.DialogResult = [System.Windows.Forms.DialogResult]::OK; $form.Close(); return }
    if ($cancelRect.Contains($x, $y)) { $form.DialogResult = [System.Windows.Forms.DialogResult]::Cancel; $form.Close(); return }

    for ($i = 0; $i -lt $rows.Count; $i++) {
        $top = $rowTop + ($rowH * $i)
        if ($y -ge $top -and $y -le ($top + $rowH - 6)) {
            if ($i -eq $sel) {
                # Another click on the selected row cycles it; the first click
                # only selects, so a stray click never changes a value.
                $rows[$i].Idx = ($rows[$i].Idx + 1) % $rows[$i].Values.Count
            } else {
                $script:sel = $i
            }
            $form.Invalidate()
            return
        }
    }
})

$form.Add_KeyDown({
    $e = $args[1]
    switch ($e.KeyCode) {
        "Up"     { if ($script:sel -gt 0) { $script:sel-- }; $form.Invalidate(); $e.Handled = $true }
        "Down"   { if ($script:sel -lt ($rows.Count - 1)) { $script:sel++ }; $form.Invalidate(); $e.Handled = $true }
        "Left"   { $r = $rows[$sel]; $r.Idx = ($r.Idx - 1 + $r.Values.Count) % $r.Values.Count; $form.Invalidate(); $e.Handled = $true }
        "Right"  { $r = $rows[$sel]; $r.Idx = ($r.Idx + 1) % $r.Values.Count; $form.Invalidate(); $e.Handled = $true }
        "Enter"  { $form.DialogResult = [System.Windows.Forms.DialogResult]::OK; $form.Close(); $e.Handled = $true }
        "Escape" { $form.DialogResult = [System.Windows.Forms.DialogResult]::Cancel; $form.Close(); $e.Handled = $true }
    }
})

$form.AcceptButton = $null
$form.CancelButton = $null

$result = $form.ShowDialog()
if ($result -ne [System.Windows.Forms.DialogResult]::OK) {
    exit 1
}

$presetOut = $rows[0].Values[$rows[0].Idx].ToLower()
$vrsOut = $rows[1].Values[$rows[1].Idx].ToLower()
$fgOut = $rows[2].Values[$rows[2].Idx].ToLower()
$guardOut = $rows[3].Values[$rows[3].Idx].ToLower()
$displayOut = $rows[4].Values[$rows[4].Idx].ToLower()
$autoScaleOut = $rows[5].Values[$rows[5].Idx].ToLower()

[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
[Console]::Out.WriteLine("preset=$presetOut")
[Console]::Out.WriteLine("vrs=$vrsOut")
[Console]::Out.WriteLine("fg=$fgOut")
[Console]::Out.WriteLine("guard=$guardOut")
[Console]::Out.WriteLine("display=$displayOut")
[Console]::Out.WriteLine("autoscale=$autoScaleOut")
exit 0
