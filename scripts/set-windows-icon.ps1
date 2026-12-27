param(
    [Parameter(Mandatory)][string] $Executable,
    [Parameter(Mandatory)][string] $Icon
)
$ErrorActionPreference = 'Stop'

if (-not ('Sorty.IconWriter' -as [type])) {
    Add-Type -TypeDefinition @'
using System;
using System.IO;
using System.ComponentModel;
using System.Runtime.InteropServices;

namespace Sorty {
    public static class IconWriter {
        [DllImport("kernel32.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        static extern IntPtr BeginUpdateResource(string path, bool deleteExisting);
        [DllImport("kernel32.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        static extern bool UpdateResource(IntPtr handle, IntPtr type, IntPtr id,
                                          ushort language, byte[] data, uint size);
        [DllImport("kernel32.dll", CharSet=CharSet.Unicode, SetLastError=true)]
        static extern bool EndUpdateResource(IntPtr handle, bool discard);

        static void Write(IntPtr handle, int type, int id, byte[] data) {
            if (!UpdateResource(handle, (IntPtr)type, (IntPtr)id, 0, data, (uint)data.Length))
                throw new Win32Exception(Marshal.GetLastWin32Error());
        }

        public static void Embed(string exe, byte[] ico) {
            using (var reader = new BinaryReader(new MemoryStream(ico)))
            using (var group = new MemoryStream())
            using (var writer = new BinaryWriter(group)) {
                if (reader.ReadUInt16() != 0 || reader.ReadUInt16() != 1)
                    throw new InvalidDataException("Expected a Windows ICO file.");
                int count = reader.ReadUInt16();
                if (count == 0 || 6 + 16 * count > ico.Length)
                    throw new InvalidDataException("Invalid icon directory.");
                writer.Write(ico, 0, 6);
                // Go's stripped PE still points at an empty COFF symbol table.
                // Windows moves that section when adding .rsrc but leaves the
                // file offset stale. Omit the unused pointer before embedding.
                using (var stream = File.Open(exe, FileMode.Open, FileAccess.ReadWrite))
                using (var pe = new BinaryReader(stream)) {
                    stream.Position = 0x3c;
                    int header = pe.ReadInt32();
                    stream.Position = header;
                    if (pe.ReadUInt32() != 0x4550 || pe.ReadUInt16() != 0x8664)
                        throw new InvalidDataException("Expected an amd64 Windows executable.");
                    stream.Position = header + 16;
                    if (pe.ReadUInt32() != 0)
                        throw new InvalidDataException("Expected a stripped executable.");
                    stream.Position = header + 12;
                    stream.Write(new byte[4], 0, 4);
                }
                IntPtr handle = BeginUpdateResource(exe, false);
                if (handle == IntPtr.Zero) throw new Win32Exception(Marshal.GetLastWin32Error());
                try {
                    // RT_GROUP_ICON replaces each ICO file offset with a 16-bit RT_ICON ID.
                    for (int id = 1; id <= count; id++) {
                        writer.Write(reader.ReadBytes(8));
                        int size = reader.ReadInt32(), offset = reader.ReadInt32();
                        if (size <= 0 || offset < 6 + 16 * count || offset > ico.Length - size)
                            throw new InvalidDataException("Invalid icon frame.");
                        writer.Write(size);
                        writer.Write((ushort)id);
                        byte[] frame = new byte[size];
                        Buffer.BlockCopy(ico, offset, frame, 0, size);
                        Write(handle, 3, id, frame);
                    }
                    Write(handle, 14, 1, group.ToArray());
                } catch {
                    EndUpdateResource(handle, true);
                    throw;
                }
                if (!EndUpdateResource(handle, false))
                    throw new Win32Exception(Marshal.GetLastWin32Error());
            }
        }
    }
}
'@
}

[Sorty.IconWriter]::Embed((Get-Item -LiteralPath $Executable).FullName,
    [IO.File]::ReadAllBytes((Get-Item -LiteralPath $Icon).FullName))
