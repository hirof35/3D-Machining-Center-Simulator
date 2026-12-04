import SwiftUI
import SceneKit

// MARK: - 1. Gコードデータモデル & パーサー
struct GCodeCommand {
    let mode: String
    let position: SCNVector3
}

class GCodeParser {
    static func parse(_ code: String) -> [GCodeCommand] {
        var commands: [GCodeCommand] = []
        var currentX: Float = 0
        var currentY: Float = 0
        var currentZ: Float = 20
        var currentMode = "G00"
        
        let lines = code.components(separatedBy: .newlines)
        for line in lines {
            let trimmed = line.trimmingCharacters(in: .whitespaces).uppercased()
            if trimmed.isEmpty { continue }
            
            let tokens = trimmed.components(separatedBy: .whitespaces)
            for token in tokens {
                if token.hasPrefix("G") {
                    currentMode = token
                } else if token.hasPrefix("X"), let val = Float(token.dropFirst()) {
                    currentX = val
                } else if token.hasPrefix("Y"), let val = Float(token.dropFirst()) {
                    currentY = val
                } else if token.hasPrefix("Z"), let val = Float(token.dropFirst()) {
                    currentZ = val
                }
            }
            commands.append(GCodeCommand(
                mode: currentMode,
                position: SCNVector3(currentX, currentZ, -currentY) // SceneKit座標系へ変換(Y-up)
            ))
        }
        return commands
    }
}

// MARK: - 2. SceneKit 3Dビュー
struct MachiningSceneView: View {
    @State private var scene = SCNScene()
    @State private var toolNode = SCNNode()
    @State private var gcodeText = """
    G00 X0 Y0 Z20
    G00 X20 Y20 Z5
    G01 Z-5
    G01 X80 Y20
    G01 X80 Y80
    G01 X20 Y80
    G01 X20 Y20
    G00 Z20
    """
    
    var body: some View {
        VStack {
            SceneView(
                scene: scene,
                pointOfView: nil,
                options: [.allowsCameraControl, .autoenablesDefaultLighting]
            )
            .frame(maxWidth: .infinity, maxHeight: .infinity)
            .onAppear(perform: setupScene)
            
            HStack {
                TextEditor(text: $gcodeText)
                    .font(.system(.body, design: .monospaced))
                    .frame(height: 120)
                    .border(Color.gray)
                
                Button("Run CNC") {
                    executeGCode()
                }
                .buttonStyle(.borderedProminent)
                .padding()
            }
            .padding()
        }
    }
    
    private func setupScene() {
        scene.background.contents = NSColor.darkGray // iOSの場合は UIColor.darkGray
        
        // ワーク（被削材: 100x20x100）
        let workBox = SCNBox(width: 100, height: 20, length: 100, chamferRadius: 0)
        workBox.firstMaterial?.diffuse.contents = NSColor.systemBlue.withAlphaComponent(0.6)
        let workNode = SCNNode(geometry: workBox)
        workNode.position = SCNVector3(50, -10, -50)
        scene.rootNode.addChildNode(workNode)
        
        // エンドミル（工具）
        let cylinder = SCNCylinder(radius: 3, height: 40)
        cylinder.firstMaterial?.diffuse.contents = NSColor.orange
        toolNode = SCNNode(geometry: cylinder)
        toolNode.position = SCNVector3(0, 40, 0)
        scene.rootNode.addChildNode(toolNode)
    }
    
    private func executeGCode() {
        let commands = GCodeParser.parse(gcodeText)
        var actions: [SCNAction] = []
        
        for cmd in commands {
            // 工具の先端が指定座標に来るようにY軸(+20)をオフセット
            let targetPos = SCNVector3(cmd.position.x, cmd.position.y + 20, cmd.position.z)
            let duration: TimeInterval = (cmd.mode == "G00") ? 0.3 : 0.8
            let moveAction = SCNAction.move(to: targetPos, duration: duration)
            actions.append(moveAction)
        }
        
        toolNode.runAction(SCNAction.sequence(actions))
    }
}
