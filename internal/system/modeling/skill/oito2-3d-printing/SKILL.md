---
name: oito2-3d-printing
description: Model, check and export parts for FDM 3D printing with Blender, and hand them to CrealityPrint. Use when the user asks to create, edit, repair, scale, letter or colour a model to be 3D printed; to export an STL or 3MF; or to make a mesh watertight (manifold) for the slicer.
license: GPL-3.0-or-later
metadata:
  author: OITO2 (Perci82 System)
---

# 3D printing with Blender and CrealityPrint

The goal is a file the user opens in **CrealityPrint** and prints without fixing anything:
millimetre-accurate, watertight, lying on the bed, inside the build plate. Blender does the
modelling and the checks; CrealityPrint (a slicer) turns the file into G-code. Never write or
edit G-code yourself.

## Tools on this computer

Perci82 System installed these for the current user:

| Tool | How to reach it |
|---|---|
| Blender (latest stable) | `blender` (in `~/.local/bin`); headless: `blender -b --python script.py` |
| Blender MCP server | The `blender` MCP tools, when Blender is open with the MCP add-on running |
| 3D Print Toolbox | Blender extension `bl_ext.blender_org.print3d_toolbox` (enabled) |
| 3MF Import/Export | Blender extension `bl_ext.blender_org.ThreeMF_io` (enabled) |
| CrealityPrint | `crealityprint <file>` opens the file in the CrealityPrint window |

CrealityPrint on Linux has no headless mode: `crealityprint --info`, `--slice` and similar options
are rejected, and any other call opens its window. Do every check in Blender, then tell the user
which file to open (or run `crealityprint <file>` only when they ask you to open it).

If the MCP tools are not available, ask the user to open Blender (the add-on starts its server
when Blender opens), or work headless with `blender -b`.

## Workflow

1. **Ask, don't invent.** Get every size that matters in one list: what the part mates with
   (diameters, hole spacing, thicknesses measured with a caliper), the printer model and nozzle,
   the filament (PLA, PETG, ABS/ASA, TPU) and how many colours. Never replace a missing
   measurement with a "typical" value.
2. **Set the scene to millimetres** before modelling:
   `scene.unit_settings.system = 'METRIC'`, `scene.unit_settings.length_unit = 'MILLIMETERS'`,
   `scene.unit_settings.scale_length = 0.001`. Then 1 Blender unit = 1 mm.
3. **Model with parameters.** Keep every size as a named value at the top of the script, with
   where it came from (measured, tolerance, chosen).
4. **Clean the mesh** of every printed object:
   - apply rotation and scale (`bpy.ops.object.transform_apply(location=False, rotation=True, scale=True)`);
   - apply the modifiers that should be printed;
   - Merge by Distance (`bpy.ops.mesh.remove_doubles()`, about 0.01 mm);
   - recalculate normals outside (`bpy.ops.mesh.normals_make_consistent(inside=False)`).
5. **Check with the 3D Print Toolbox** (`bpy.ops.mesh.print3d_check_all()`): there must be no
   non-manifold edges, no intersecting faces, no zero-area faces, and no wall thinner than the
   minimum below. Fix the cause and check again; `bpy.ops.mesh.print3d_clean_non_manifold()`
   helps with small holes. Rebuild a base that stays broken instead of patching it.
6. **Place it for printing:** the largest flat face down, the object resting on Z = 0, inside the
   printer's bed area. Explain the orientation (layer strength, overhangs, supports).
7. **Export** next to the user's project, never into the Blender or Perci folders:
   - one colour: binary STL,
     `bpy.ops.wm.stl_export(filepath=..., export_selected_objects=True, apply_modifiers=True, global_scale=1.0)`
     with the scene in millimetres (use `global_scale=1000` only if the scene is in metres);
   - several colours: 3MF with the ThreeMF_io extension, **one object made of several parts**,
     one part per colour (see below).
8. **Report:** the file path, the key sizes, the orientation, the filament, and that the user
   should open it in CrealityPrint and read the slicer's warnings before printing.

## Design rules (0.4 mm nozzle, 0.2 mm layers)

| Rule | Value |
|---|---|
| Thinnest wall or stroke | 0.9 mm (two perimeters); never below one extrusion width (0.45 mm) |
| Raised detail or lettering | at least 0.3 mm; 0.8 to 1 mm for crisp colour lettering |
| Engraved detail | at least 0.5 mm deep |
| Smallest island | 2 mm across |
| Text | cap height of 10 mm or more, bold sans-serif fonts; script fonts break up |
| Base under raised text | 2.4 mm (12 layers); 3 mm for plates wider than 150 mm |
| Overhangs | up to 45° without supports; bridges as short as possible |
| Holes and fits | add clearance: about 0.2 mm for a sliding fit, 0.1 mm for a press fit, then test |

## Multi-colour parts

- Colour is a **filament slot**, not an RGB value: each part goes to one extruder or CFS/AMS slot.
- Build **one object with several parts**, not separate objects: separate objects are moved
  around independently and trigger "too close to others" warnings.
- Parts should touch, not overlap (an overlap prints double walls). Raised lettering 1 mm above
  the surface reads better than flush inlays.
- Put the largest or darkest part on slot 1 to reduce purge waste. Every colour change purges
  filament; a prime tower is normal.

## Pitfalls

- Blender 4.2+ has no built-in 3MF support: it comes from the ThreeMF_io extension. In
  background scripts enable it first:
  `addon_utils.enable("bl_ext.blender_org.ThreeMF_io", default_set=True)`.
- The 3MF importer converts millimetres to metres (object scale 0.001): apply the scale or keep
  one unit convention in the whole scene before exporting.
- Text converted from a font has duplicated vertices at the seams: Merge by Distance after
  converting it to a mesh.
- A model outside the bed shows grey in CrealityPrint and does not slice: move it inside.
- Objects that look fine in the viewport can still be open meshes: trust the 3D Print Toolbox,
  not the render.

## Credits

The design rules and pitfalls follow the notes of
[creality-print-skill](https://github.com/KeWang0622/creality-print-skill) by Ke Wang (MIT).
