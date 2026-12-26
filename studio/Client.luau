if not game:GetService("RunService"):IsStudio() then return end
local player=game.Players.LocalPlayer
local event=game.ReplicatedStorage:WaitForChild("RouteHeartbeat")
local input=game:GetService("UserInputService")
local gui=Instance.new("ScreenGui")
gui.Name,gui.ResetOnSpawn,gui.Parent="RouteLabHUD",false,player:WaitForChild("PlayerGui")
local label=Instance.new("TextLabel")
label.Size,label.Position,label.AnchorPoint=UDim2.fromOffset(350,42),UDim2.fromScale(0.5,0.03),Vector2.new(0.5,0)
label.Font,label.TextSize,label.TextColor3=Enum.Font.GothamBold,15,Color3.new(1,1,1)
label.BackgroundColor3,label.BackgroundTransparency=Color3.fromRGB(17,17,22),0.08
label.Text,label.Parent="SD   /   AUTO ROUTE",gui
Instance.new("UICorner",label)
local stroke=Instance.new("UIStroke",label)
stroke.Color,stroke.ApplyStrokeMode=Color3.fromRGB(240,50,70),Enum.ApplyStrokeMode.Border
local focus=true
input.WindowFocusReleased:Connect(function() focus=false;event:FireServer(false) end)
input.WindowFocused:Connect(function() focus=true end)
local controls=require(player.PlayerScripts:WaitForChild("PlayerModule")):GetControls()
if event:GetAttribute("Standalone") then
    input.InputBegan:Connect(function(key,processed)
        if focus and not processed and key.KeyCode==Enum.KeyCode.K then event:FireServer(true,"toggle") end
    end)
end
local locked=false
while task.wait(0.32) do
    local valid=focus and gui.Parent==player.PlayerGui and gui.Enabled and label.Parent==gui and label.Visible
    local moving=valid and player:GetAttribute("AutoMoving")==true
    if moving~=locked then
        if moving then controls:Disable() else controls:Enable() end
        locked=moving
    end
    label.Text=player:GetAttribute("RouteStage") or "SD   /   AUTO ROUTE"
    event:FireServer(valid)
end
